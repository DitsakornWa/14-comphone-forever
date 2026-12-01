package com.comphone.app

import java.io.File
import java.util.concurrent.LinkedBlockingQueue
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicBoolean
import kotlin.concurrent.thread

/** Runs the bundled cloudflared quick tunnel and returns its https host. */
class QuickTunnel(
    private val binary: File,
    private val homeDir: File,
    private val dnsServers: List<String>,
    private val certFile: File,
) {
    @Volatile
    private var process: Process? = null
    private val stopped = AtomicBoolean(false)

    fun start(port: Int): String {
        stopped.set(false)
        var last = "Internet link did not start"
        repeat(2) {
            if (stopped.get()) throw IllegalStateException("Internet link stopped")
            try {
                return startOnce(port)
            } catch (e: Exception) {
                last = e.message ?: last
                if (stopped.get()) throw IllegalStateException("Internet link stopped")
            }
        }
        throw IllegalStateException(last)
    }

    fun stop() {
        stopped.set(true)
        process?.destroyForcibly()
        process = null
    }

    private fun startOnce(port: Int): String {
        val proc = ProcessBuilder(
            binary.absolutePath,
            "tunnel",
            "--url",
            "http://127.0.0.1:$port",
            "--no-autoupdate",
        )
            .directory(homeDir)
            .redirectErrorStream(true)
            .apply {
                environment().putAll(
                    environmentFor(
                        homeDir.absolutePath,
                        dnsServers,
                        certFile.absolutePath,
                    ),
                )
            }
            .start()
        process = proc
        val lines = LinkedBlockingQueue<String>()
        val readerDone = AtomicBoolean(false)
        thread(isDaemon = true, name = "cloudflared-log") {
            try {
                proc.inputStream.bufferedReader().useLines { seq ->
                    seq.forEach { lines.offer(it) }
                }
            } catch (_: Exception) {
            } finally {
                readerDone.set(true)
            }
        }
        val deadline = System.currentTimeMillis() + 45_000
        val kept = StringBuilder()
        while (System.currentTimeMillis() < deadline) {
            if (stopped.get()) {
                proc.destroyForcibly()
                throw IllegalStateException("Internet link stopped")
            }
            val line = lines.poll(200, TimeUnit.MILLISECONDS)
            if (line == null) {
                if (readerDone.get() && !proc.isAlive) break
                continue
            }
            if (kept.length < 2000) kept.append(line).append('\n')
            val url = WifiSession.publishedTunnelURL(line)
            if (url != null) return url
        }
        proc.destroyForcibly()
        throw IllegalStateException(failureMessage(kept.toString()))
    }

    private fun failureMessage(log: String): String {
        val line = log.lineSequence()
            .map { it.trim() }
            .lastOrNull { it.contains("failed", ignoreCase = true) || it.contains(" ERR ") }
            ?: log.trim()
        val short = if (line.length > 180) line.takeLast(180) else line
        if (short.contains("::1") || short.contains("connection refused", ignoreCase = true)) {
            return "Internet link did not start. The phone could not look up the tunnel address."
        }
        if (short.isBlank()) return "Internet link did not start."
        return "Internet link did not start. $short"
    }

    companion object {
        /**
         * The tunnel program is a Linux build. It does not see Android's
         * certificate store, so SSL_CERT_FILE points at the bundled public roots.
         */
        fun environmentFor(homeDir: String, dnsServers: List<String>, certFile: String): Map<String, String> {
            val env = linkedMapOf(
                "HOME" to homeDir,
                "TMPDIR" to homeDir,
                "SSL_CERT_FILE" to certFile,
            )
            if (dnsServers.isNotEmpty()) {
                env["COMPHONE_DNS"] = dnsServers.joinToString(",")
            }
            return env
        }

        fun binary(nativeLibraryDir: String): File? {
            val file = File(nativeLibraryDir, "libcloudflared.so")
            return if (file.isFile && file.length() > 0) file else null
        }
    }
}
