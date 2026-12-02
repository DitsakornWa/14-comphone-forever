package com.comphone.app

import java.io.File
import java.net.HttpURLConnection
import java.net.URL

/**
 * The repository lines match core/update/github.txt.
 * A release is the Windows program and the Android package. The web page is not a download.
 */
object GithubUpdate {
    const val repo = "DitsakornWa/14-comphone-forever"
    const val page = "https://github.com/DitsakornWa/14-comphone-forever"
    const val exeName = "ComPhone.exe"
    const val apkName = "ComPhone.apk"

    class NoRelease : Exception()

    data class Release(val version: String, val exeUrl: String, val apkUrl: String)

    fun versionName(tag: String): String {
        val trimmed = tag.trim()
        return if (trimmed.startsWith("v") || trimmed.startsWith("V")) trimmed.substring(1) else trimmed
    }

    fun isNewer(current: String, latest: String): Boolean {
        return compare(versionName(latest), versionName(current)) > 0
    }

    fun parse(body: String): Release {
        val tag = jsonString(body, "tag_name").orEmpty()
        val exe = assetUrl(body, exeName)
        val apk = assetUrl(body, apkName)
        if (tag.isBlank() || exe.isBlank() || apk.isBlank()) {
            throw IllegalArgumentException("the release does not contain $exeName and $apkName")
        }
        return Release(versionName(tag), exe, apk)
    }

    fun repoFromPage(page: String): String {
        var value = page.trim().removeSuffix(".git").trimEnd('/')
        val prefix = "https://github.com/"
        if (!value.lowercase().startsWith(prefix)) {
            throw IllegalArgumentException("The address must be a GitHub page.")
        }
        val parts = value.substring(prefix.length).split('/')
        if (parts.size < 2 || parts[0].isBlank() || parts[1].isBlank()) {
            throw IllegalArgumentException("The address must be a GitHub page.")
        }
        return parts[0] + "/" + parts[1]
    }

    fun fetchLatest(repoName: String = repo): Release {
        val conn = open("https://api.github.com/repos/$repoName/releases/latest")
        conn.setRequestProperty("Accept", "application/vnd.github+json")
        try {
            if (conn.responseCode == 404) throw NoRelease()
            if (conn.responseCode != 200) error("GitHub answered ${conn.responseCode}")
            return parse(conn.inputStream.bufferedReader().readText())
        } finally {
            conn.disconnect()
        }
    }

    fun download(url: String, dest: File) {
        dest.parentFile?.mkdirs()
        val conn = open(url)
        try {
            if (conn.responseCode != 200) error("download answered ${conn.responseCode}")
            conn.inputStream.use { input ->
                dest.outputStream().use { output -> input.copyTo(output) }
            }
        } finally {
            conn.disconnect()
        }
    }

    private fun open(url: String): HttpURLConnection {
        val conn = URL(url).openConnection() as HttpURLConnection
        conn.instanceFollowRedirects = true
        conn.connectTimeout = 20_000
        conn.readTimeout = 120_000
        conn.setRequestProperty("User-Agent", "ComPhone")
        return conn
    }

    private fun assetUrl(body: String, name: String): String {
        val markers = listOf("\"name\": \"$name\"", "\"name\":\"$name\"")
        for (marker in markers) {
            val at = body.indexOf(marker)
            if (at < 0) continue
            val window = body.substring(at, minOf(body.length, at + 1200))
            val url = jsonString(window, "browser_download_url")
            if (!url.isNullOrBlank()) return url
        }
        return ""
    }

    private fun jsonString(body: String, key: String): String? {
        val keyAt = body.indexOf("\"$key\"")
        if (keyAt < 0) return null
        val colon = body.indexOf(':', keyAt)
        if (colon < 0) return null
        val first = body.indexOf('"', colon + 1)
        val second = if (first < 0) -1 else body.indexOf('"', first + 1)
        if (first < 0 || second < 0) return null
        return body.substring(first + 1, second)
    }

    private fun compare(a: String, b: String): Int {
        val asParts = parts(a)
        val bsParts = parts(b)
        val n = maxOf(asParts.size, bsParts.size)
        for (i in 0 until n) {
            val av = asParts.getOrElse(i) { 0 }
            val bv = bsParts.getOrElse(i) { 0 }
            if (av != bv) return av - bv
        }
        return 0
    }

    private fun parts(name: String): List<Int> {
        val out = mutableListOf<Int>()
        var cur = -1
        fun flush() {
            if (cur >= 0) {
                out.add(cur)
                cur = -1
            }
        }
        for (ch in name) {
            if (ch.isDigit()) {
                if (cur < 0) cur = 0
                cur = cur * 10 + (ch - '0')
            } else {
                flush()
            }
        }
        flush()
        return out
    }
}
