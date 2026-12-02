package com.comphone.app.session

import com.comphone.app.crypto.ComPhoneCrypto
import fi.iki.elonen.NanoHTTPD
import org.json.JSONArray
import org.json.JSONObject
import java.io.ByteArrayInputStream
import java.io.ByteArrayOutputStream
import java.io.File
import java.util.UUID
import java.util.zip.ZipEntry
import java.util.zip.ZipOutputStream

data class FileItem(val id: String, val name: String, val size: Long, val path: String)

data class HostInfo(
    val versionName: String,
    val versionCode: Int,
)

class SessionHttpServer(
    port: Int,
    private val joinCode: String,
    private val files: List<FileItem>,
    private val assetDir: File?,
    private val webRoot: File?,
    private val host: HostInfo,
) : NanoHTTPD("0.0.0.0", port) {

    private val proof = ComPhoneCrypto.proofToken(joinCode)
    private val key = ComPhoneCrypto.deriveKey(joinCode)
    val expiresAt = System.currentTimeMillis() + 30 * 60 * 1000L

    override fun serve(session: IHTTPSession): Response {
        if (System.currentTimeMillis() > expiresAt) {
            return cors(json(JSONObject().put("error", "expired"), Response.Status.NOT_FOUND))
        }
        if (session.method == Method.OPTIONS) {
            return cors(newFixedLengthResponse(Response.Status.NO_CONTENT, MIME_PLAINTEXT, ""))
        }
        val uri = session.uri.substringBefore('?')
        return cors(
            when {
                uri == "/api/session" -> json(sessionMeta())
                uri == "/api/join" && session.method == Method.POST -> handleJoin(session)
                uri == "/api/files" -> handleFiles(session)
                uri.startsWith("/api/files/") -> handleDownload(session, uri.removePrefix("/api/files/"))
                uri == "/api/zip" -> handleZip(session)
                uri.startsWith("/install/") -> handleInstall(uri.removePrefix("/install/"))
                else -> serveStatic(uri.substringBefore('?'))
            }
        )
    }

    companion object {
        private val joinCodeRe = Regex("^[A-HJ-NP-Z2-9]{4,6}$")

        fun isJoinCode(raw: String): Boolean {
            val code = raw.uppercase().replace("-", "").trim()
            return joinCodeRe.matches(code)
        }

        fun pathCode(code: String): String {
            val c = code.uppercase().replace("-", "")
            return if (c.length == 4) c.substring(0, 2) + "-" + c.substring(2) else c
        }

        fun format(host: String, port: Int, code: String): String {
            val portPart = if (port == 80) "" else ":$port"
            return "http://$host$portPart/${pathCode(code)}"
        }

        fun typeable(full: String): String {
            return if (full.startsWith("http://")) full.removePrefix("http://") else full
        }

        fun isRealWindowsProgram(file: File): Boolean {
            if (!file.isFile || file.length() < 500_000L) return false
            val head = ByteArray(2)
            file.inputStream().use { input ->
                if (input.read(head) < 2) return false
            }
            return head[0] == 'M'.code.toByte() && head[1] == 'Z'.code.toByte()
        }
    }

    private fun cors(response: Response): Response {
        response.addHeader("Access-Control-Allow-Origin", "*")
        response.addHeader("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
        response.addHeader("Access-Control-Allow-Headers", "Content-Type, X-Join-Proof")
        return response
    }

    private fun sessionMeta(): JSONObject {
        val install = JSONObject()
            .put("windows", assetDir != null && isRealWindowsProgram(File(assetDir, "ComPhone.exe")))
            .put("android", artifact("ComPhone.apk") != null)
            .put("androidVersionName", host.versionName)
            .put("androidVersionCode", host.versionCode)
            .put("windowsVersionName", host.versionName)
        return JSONObject()
            .put("id", joinCode)
            .put("fileCount", files.size)
            .put("host", JSONObject()
                .put("versionName", host.versionName)
                .put("versionCode", host.versionCode))
            .put("install", install)
    }

    private fun handleJoin(session: IHTTPSession): Response {
        return try {
            val map = HashMap<String, String>()
            session.parseBody(map)
            var body = map["postData"] ?: ""
            if (body.isBlank()) {
                body = readBody(session)
            }
            val code = JSONObject(if (body.isBlank()) "{}" else body)
                .optString("code")
                .uppercase()
                .replace("-", "")
                .trim()
            if (code != joinCode) {
                json(JSONObject().put("error", "invalid code"), Response.Status.UNAUTHORIZED)
            } else {
                json(JSONObject().put("proof", proof).put("id", joinCode))
            }
        } catch (e: Exception) {
            json(JSONObject().put("error", "join failed: ${e.message}"), Response.Status.BAD_REQUEST)
        }
    }

    private fun readBody(session: IHTTPSession): String {
        val len = session.headers["content-length"]?.toIntOrNull() ?: 512
        val buf = ByteArray(maxOf(len, 64))
        val n = session.inputStream?.read(buf) ?: 0
        return if (n > 0) String(buf, 0, n, Charsets.UTF_8) else "{}"
    }

    private fun requireProof(session: IHTTPSession): Boolean {
        val h = session.headers.entries.firstOrNull {
            it.key.equals("x-join-proof", true)
        }?.value ?: session.parms["proof"]
        return h == proof
    }

    private fun handleFiles(session: IHTTPSession): Response {
        if (!requireProof(session)) return json(JSONObject().put("error", "unauthorized"), Response.Status.UNAUTHORIZED)
        val arr = JSONArray()
        files.forEach { f ->
            arr.put(JSONObject().put("id", f.id).put("name", f.name).put("size", f.size))
        }
        return json(JSONObject().put("files", arr))
    }

    private fun handleDownload(session: IHTTPSession, id: String): Response {
        if (!requireProof(session)) {
            return newFixedLengthResponse(Response.Status.UNAUTHORIZED, MIME_PLAINTEXT, "unauthorized")
        }
        val cleanId = id.substringBefore('?')
        val plain = session.parms["plain"] == "1" || id.contains("plain=1")
        val f = files.find { it.id == cleanId }
            ?: return newFixedLengthResponse(Response.Status.NOT_FOUND, MIME_PLAINTEXT, "not found")
        val data = File(f.path).readBytes()
        if (plain) {
            val res = newFixedLengthResponse(
                Response.Status.OK,
                "application/octet-stream",
                ByteArrayInputStream(data),
                data.size.toLong()
            )
            res.addHeader("Content-Disposition", "attachment; filename=\"${f.name}\"")
            return res
        }
        val blob = ComPhoneCrypto.encrypt(key, data)
        val res = newFixedLengthResponse(Response.Status.OK, "application/octet-stream", ByteArrayInputStream(blob), blob.size.toLong())
        res.addHeader("X-Filename", f.name)
        return res
    }

    private fun handleZip(session: IHTTPSession): Response {
        if (!requireProof(session)) {
            return newFixedLengthResponse(Response.Status.UNAUTHORIZED, MIME_PLAINTEXT, "unauthorized")
        }
        val plain = session.parms["plain"] == "1"
        val baos = ByteArrayOutputStream()
        ZipOutputStream(baos).use { zos ->
            files.forEach { f ->
                zos.putNextEntry(ZipEntry(f.name))
                zos.write(File(f.path).readBytes())
                zos.closeEntry()
            }
        }
        val zipBytes = baos.toByteArray()
        if (plain) {
            val res = newFixedLengthResponse(
                Response.Status.OK,
                "application/zip",
                ByteArrayInputStream(zipBytes),
                zipBytes.size.toLong()
            )
            res.addHeader("Content-Disposition", "attachment; filename=\"comphone-files.zip\"")
            return res
        }
        val blob = ComPhoneCrypto.encrypt(key, zipBytes)
        return newFixedLengthResponse(Response.Status.OK, "application/octet-stream", ByteArrayInputStream(blob), blob.size.toLong())
    }

    private fun handleInstall(kind: String): Response {
        val name = when (kind.lowercase().substringBefore('?')) {
            "windows" -> "ComPhone.exe"
            "android" -> "ComPhone.apk"
            else -> return newFixedLengthResponse(Response.Status.NOT_FOUND, MIME_PLAINTEXT, "missing")
        }
        val file = artifact(name) ?: return newFixedLengthResponse(Response.Status.NOT_FOUND, MIME_PLAINTEXT, "artifact not available")
        if (name.endsWith(".exe") && !isRealWindowsProgram(file)) {
            return newFixedLengthResponse(Response.Status.NOT_FOUND, MIME_PLAINTEXT, "artifact not available")
        }
        val bytes = file.readBytes()
        val mime = if (name.endsWith(".apk")) "application/vnd.android.package-archive" else "application/octet-stream"
        val res = newFixedLengthResponse(Response.Status.OK, mime, ByteArrayInputStream(bytes), bytes.size.toLong())
        res.addHeader("Content-Disposition", "attachment; filename=\"$name\"")
        return res
    }

    private fun artifact(name: String): File? {
        val dir = assetDir ?: return null
        val f = File(dir, name)
        return if (f.isFile) f else null
    }

    private fun serveStatic(uri: String): Response {
        val path = uri.trimStart('/')
        if (path.isEmpty() || isJoinCode(path)) {
            return serveWebFile("index.html") ?: fallbackHtml()
        }
        return serveWebFile(path) ?: fallbackHtml()
    }

    private fun serveWebFile(name: String): Response? {
        val file = when {
            webRoot != null && File(webRoot, name).isFile -> File(webRoot, name)
            else -> null
        } ?: return null
        val mime = when {
            name.endsWith(".css") -> "text/css"
            name.endsWith(".js") -> "application/javascript"
            else -> "text/html"
        }
        return newFixedLengthResponse(Response.Status.OK, mime, file.readText())
    }

    private fun fallbackHtml(): Response {
        val html = """<!DOCTYPE html><html><body><h1>ComPhone</h1><p>Code: $joinCode</p></body></html>"""
        return newFixedLengthResponse(Response.Status.OK, "text/html", html)
    }

    private fun json(obj: JSONObject, status: Response.Status = Response.Status.OK): Response =
        newFixedLengthResponse(status, "application/json", obj.toString())
}

fun newJoinCode(): String {
    val alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
    val rnd = java.security.SecureRandom()
    return (1..4).map { alphabet[rnd.nextInt(alphabet.length)] }.joinToString("")
}

fun newFileId(): String = UUID.randomUUID().toString().replace("-", "").take(16)
