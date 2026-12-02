package com.comphone.app

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.Service
import android.content.Intent
import android.net.ConnectivityManager
import android.os.Build
import android.os.IBinder
import androidx.core.app.NotificationCompat
import com.comphone.app.session.FileItem
import com.comphone.app.session.HostInfo
import com.comphone.app.session.SessionHttpServer
import com.comphone.app.session.newFileId
import com.comphone.app.session.newJoinCode
import fi.iki.elonen.NanoHTTPD
import java.io.File
import java.net.Inet4Address
import java.net.NetworkInterface
import kotlin.concurrent.thread

class SessionService : Service() {
    companion object {
        const val ACTION_START = "com.comphone.START"
        const val ACTION_STOP = "com.comphone.STOP"
        const val EXTRA_PATHS = "paths"
        const val EXTRA_INTERNET = "internet"
        @Volatile var joinCode: String? = null
        @Volatile var port: Int = 8765
        @Volatile var primaryUrl: String? = null
        @Volatile var running: Boolean = false
        @Volatile var starting: Boolean = false
        @Volatile var lastError: String? = null
    }

    private var server: SessionHttpServer? = null
    private var tunnel: QuickTunnel? = null
    private val sessionLock = Any()
    @Volatile private var generation = 0

    override fun onBind(intent: Intent?): IBinder? = null

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        when (intent?.action) {
            ACTION_STOP -> {
                stopSession()
                stopSelf()
            }
            ACTION_START -> {
                val paths = intent.getStringArrayListExtra(EXTRA_PATHS) ?: arrayListOf()
                val useNet = intent.getBooleanExtra(EXTRA_INTERNET, false)
                val gen = synchronized(sessionLock) {
                    stopSessionLocked()
                    generation += 1
                    generation
                }
                lastError = null
                starting = true
                startForeground(1, notification("…", "Starting session"))
                thread(name = "comphone-start") {
                    try {
                        startSession(paths, useNet, gen)
                    } catch (e: Exception) {
                        if (gen == generation) {
                            lastError = e.message ?: "Could not start the session"
                            synchronized(sessionLock) {
                                if (gen == generation) stopSessionLocked()
                            }
                        }
                    } finally {
                        if (gen == generation) starting = false
                    }
                }
            }
        }
        return START_NOT_STICKY
    }

    private fun startSession(paths: List<String>, useInternet: Boolean, gen: Int) {
        val code = newJoinCode()
        val files = paths.mapNotNull { p ->
            val f = File(p)
            if (!f.isFile) return@mapNotNull null
            FileItem(newFileId(), f.name, f.length(), f.absolutePath)
        }
        val web = File(filesDir, "receive").also { ensureWebAssets(it) }
        val arts = File(filesDir, "artifacts").also { it.mkdirs() }
        stageInstallArtifacts(arts)
        val host = hostInfo()
        val srv = SessionHttpServer(8765, code, files, arts, web, host)
        srv.start(NanoHTTPD.SOCKET_READ_TIMEOUT, false)
        if (!still(gen)) {
            srv.stop()
            return
        }

        var publicBase: String? = null
        if (useInternet) {
            val bin = QuickTunnel.binary(applicationInfo.nativeLibraryDir)
            if (bin == null) {
                srv.stop()
                throw IllegalStateException("Internet link is not in this app. Install the Android download from the PC again.")
            }
            val opened = QuickTunnel(bin, cacheDir, WifiSession.tunnelDNS(linkDns()), certificateBundle())
            synchronized(sessionLock) {
                if (!still(gen)) {
                    srv.stop()
                    return
                }
                tunnel = opened
            }
            try {
                publicBase = opened.start(8765)
            } catch (e: Exception) {
                opened.stop()
                srv.stop()
                val reason = e.message ?: "Internet link did not start."
                throw IllegalStateException(
                    "The phone cannot open a local address until Internet link is available, or you choose a local address for a network the phone has joined. $reason",
                )
            }
            if (!still(gen)) {
                opened.stop()
                srv.stop()
                return
            }
        }

        val local = SessionHttpServer.format(localIp(), 8765, code)
        val link = WifiSession.primaryJoinURL(local, publicBase, useInternet)
        if (link == null) {
            srv.stop()
            tunnel?.stop()
            throw IllegalStateException("The phone cannot open a local address until Internet link is available, or you choose a local address for a network the phone has joined.")
        }
        synchronized(sessionLock) {
            if (!still(gen)) {
                srv.stop()
                tunnel?.stop()
                tunnel = null
                return
            }
            server = srv
            joinCode = code
            port = 8765
            primaryUrl = link
            running = true
            starting = false
        }
        val nm = getSystemService(NotificationManager::class.java)
        nm.notify(1, notification(code, link))
    }

    private fun still(gen: Int) = gen == generation

    private fun certificateBundle(): File {
        val out = File(cacheDir, "cacert.pem")
        assets.open("cacert.pem").use { input ->
            out.outputStream().use { output -> input.copyTo(output) }
        }
        return out
    }

    private fun linkDns(): List<String> {
        val cm = getSystemService(ConnectivityManager::class.java) ?: return emptyList()
        val props = cm.getLinkProperties(cm.activeNetwork) ?: return emptyList()
        return props.dnsServers.mapNotNull { it.hostAddress }
    }

    private fun hostInfo(): HostInfo {
        val pkg = packageManager.getPackageInfo(packageName, 0)
        val code = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.P) {
            pkg.longVersionCode.toInt()
        } else {
            @Suppress("DEPRECATION")
            pkg.versionCode
        }
        return HostInfo(pkg.versionName ?: "0.0.0", code)
    }

    /** Serve the installed APK, and the Windows program bundled in this app. */
    private fun stageInstallArtifacts(dir: File) {
        try {
            val src = File(applicationInfo.sourceDir)
            if (src.isFile) {
                src.copyTo(File(dir, "ComPhone.apk"), overwrite = true)
            }
        } catch (_: Exception) {
        }
        val exe = File(dir, "ComPhone.exe")
        val copied = copyAsset("install/ComPhone.exe", exe)
        if (!copied && !SessionHttpServer.isRealWindowsProgram(exe)) {
            exe.delete()
        }
    }

    private fun copyAsset(name: String, dest: File): Boolean {
        return try {
            assets.open(name).use { input ->
                dest.outputStream().use { output -> input.copyTo(output) }
            }
            SessionHttpServer.isRealWindowsProgram(dest)
        } catch (_: Exception) {
            false
        }
    }

    private fun ensureWebAssets(dir: File) {
        dir.mkdirs()
        listOf("index.html", "style.css", "app.js").forEach { name ->
            try {
                assets.open("receive/$name").use { input ->
                    File(dir, name).outputStream().use { output -> input.copyTo(output) }
                }
            } catch (_: Exception) {
            }
        }
    }

    private fun stopSession() {
        synchronized(sessionLock) {
            generation += 1
            stopSessionLocked()
        }
        starting = false
    }

    private fun stopSessionLocked() {
        try {
            server?.stop()
        } catch (_: Exception) {
        }
        server = null
        try {
            tunnel?.stop()
        } catch (_: Exception) {
        }
        tunnel = null
        running = false
        joinCode = null
        primaryUrl = null
        try {
            stopForeground(STOP_FOREGROUND_REMOVE)
        } catch (_: Exception) {
        }
    }

    private fun notification(code: String, link: String): Notification {
        val channelId = "comphone_session"
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            val nm = getSystemService(NotificationManager::class.java)
            nm.createNotificationChannel(
                NotificationChannel(channelId, "ComPhone session", NotificationManager.IMPORTANCE_LOW)
            )
        }
        return NotificationCompat.Builder(this, channelId)
            .setContentTitle("ComPhone sharing")
            .setContentText(link)
            .setSmallIcon(android.R.drawable.stat_sys_upload)
            .build()
    }

    private fun localIp(): String {
        val addrs = mutableListOf<Pair<String, Int>>()
        try {
            val en = NetworkInterface.getNetworkInterfaces()
            while (en.hasMoreElements()) {
                val iface = en.nextElement()
                if (!iface.isUp || iface.isLoopback) continue
                val name = iface.name.lowercase()
                if (name.contains("dummy") || name.contains("rmnet")) continue
                val ifAddrs = iface.inetAddresses
                while (ifAddrs.hasMoreElements()) {
                    val a = ifAddrs.nextElement()
                    if (a.isLoopbackAddress || a !is Inet4Address) continue
                    val ip = a.hostAddress ?: continue
                    if (ip.startsWith("169.254.")) continue
                    var score = 0
                    when {
                        ip.startsWith("192.168.43.") -> score += 200
                        ip.startsWith("192.168.137.") -> score += 190
                        ip.startsWith("192.168.") -> score += 80
                        ip.startsWith("10.") -> score += 40
                    }
                    if (name.contains("wlan") || name.contains("wifi")) score += 50
                    addrs.add(ip to score)
                }
            }
        } catch (_: Exception) {
        }
        addrs.sortByDescending { it.second }
        return addrs.firstOrNull()?.first ?: "127.0.0.1"
    }

    override fun onDestroy() {
        stopSession()
        super.onDestroy()
    }
}
