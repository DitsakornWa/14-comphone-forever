package com.comphone.app

import android.os.Bundle
import android.os.Environment
import android.widget.Button
import android.widget.CheckBox
import android.widget.EditText
import android.widget.LinearLayout
import android.widget.TextView
import androidx.appcompat.app.AppCompatActivity
import androidx.lifecycle.lifecycleScope
import com.comphone.app.crypto.ComPhoneCrypto
import com.comphone.app.session.SessionHttpServer
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import org.json.JSONObject
import java.io.File

class ReceiveActivity : AppCompatActivity() {
    private val client = OkHttpClient()
    private lateinit var store: DeviceStore

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContentView(R.layout.activity_receive)
        store = DeviceStore(this)
        renderRemembered()

        findViewById<Button>(R.id.join).setOnClickListener {
            val rawHost = findViewById<EditText>(R.id.host).text.toString().trim()
            val (host, urlCode) = parseHostInput(rawHost)
            val codeField = findViewById<EditText>(R.id.code)
            val code = (urlCode ?: codeField.text.toString())
                .trim().uppercase().replace("-", "")
            if (urlCode != null) codeField.setText(code)
            val remember = findViewById<CheckBox>(R.id.remember).isChecked
            lifecycleScope.launch { receive(host, code, remember) }
        }
    }

    private fun parseHostInput(raw: String): Pair<String, String?> {
        val s = raw.trim()
        if (s.startsWith("http://") || s.startsWith("https://")) {
            val uri = java.net.URI(s)
            val port = if (uri.port > 0) uri.port else 8765
            val base = "${uri.scheme}://${uri.host}:$port"
            val seg = uri.path.trim('/').substringBefore('/')
            val code = seg.takeIf { SessionHttpServer.isJoinCode(it) }
            return base to code
        }
        val base = if (s.contains(':')) "http://$s" else "http://$s:8765"
        return base to null
    }

    private fun renderRemembered() {
        val box = findViewById<LinearLayout>(R.id.remembered)
        box.removeAllViews()
        store.list().forEach { peer ->
            val b = Button(this).apply {
                text = "${peer.name} (${peer.host})"
                setOnClickListener {
                    findViewById<EditText>(R.id.host).setText(peer.host)
                    findViewById<EditText>(R.id.code).setText(peer.lastCode)
                }
            }
            box.addView(b)
        }
    }

    private suspend fun receive(host: String, code: String, remember: Boolean) {
        val status = findViewById<TextView>(R.id.status)
        withContext(Dispatchers.Main) { status.text = "Joining…" }
        try {
            val base = if (host.startsWith("http")) host.trimEnd('/') else "http://$host:8765"
            val sessionJson = withContext(Dispatchers.IO) { AppUpdate.fetchSession(base) }
            maybeOfferUpdate(base, sessionJson)
            val joinBody = JSONObject().put("code", code).toString()
                .toRequestBody("application/json".toMediaType())
            val joinReq = Request.Builder().url("$base/api/join").post(joinBody).build()
            val joinRes = withContext(Dispatchers.IO) { client.newCall(joinReq).execute() }
            val joinJson = JSONObject(joinRes.body?.string() ?: "{}")
            if (!joinRes.isSuccessful) throw Exception(joinJson.optString("error", "join failed"))
            val proof = joinJson.getString("proof")

            val filesReq = Request.Builder().url("$base/api/files")
                .header("X-Join-Proof", proof).get().build()
            val filesRes = withContext(Dispatchers.IO) { client.newCall(filesReq).execute() }
            val filesJson = JSONObject(filesRes.body?.string() ?: "{}")
            val arr = filesJson.getJSONArray("files")
            val key = ComPhoneCrypto.deriveKey(code)
            val outDir = File(getExternalFilesDir(Environment.DIRECTORY_DOWNLOADS), "ComPhone").also { it.mkdirs() }

            for (i in 0 until arr.length()) {
                val f = arr.getJSONObject(i)
                val id = f.getString("id")
                val name = f.getString("name")
                withContext(Dispatchers.Main) { status.text = "Downloading $name…" }
                val dl = Request.Builder().url("$base/api/files/$id")
                    .header("X-Join-Proof", proof).get().build()
                val dlRes = withContext(Dispatchers.IO) { client.newCall(dl).execute() }
                val blob = dlRes.body?.bytes() ?: continue
                val plain = ComPhoneCrypto.decrypt(key, blob)
                File(outDir, name).writeBytes(plain)
            }

            if (remember) {
                store.remember(RememberedPeer(name = host, host = host.removePrefix("http://").substringBefore(':'), lastCode = code))
                withContext(Dispatchers.Main) { renderRemembered() }
            }
            withContext(Dispatchers.Main) { status.text = "Saved to ${outDir.absolutePath}" }
        } catch (e: Exception) {
            withContext(Dispatchers.Main) { status.text = e.message ?: "failed" }
        }
    }

    private suspend fun maybeOfferUpdate(base: String, sessionJson: JSONObject) {
        val install = sessionJson.optJSONObject("install") ?: return
        if (!install.optBoolean("android")) return
        val hostCode = AppUpdate.hostAndroidVersion(sessionJson)
        val localCode = AppUpdate.localVersionCode(this)
        if (hostCode <= localCode) return
        val name = AppUpdate.hostAndroidName(sessionJson).ifBlank { "newer" }
        withContext(Dispatchers.Main) {
            androidx.appcompat.app.AlertDialog.Builder(this@ReceiveActivity)
                .setTitle("Update available")
                .setMessage("Sender has ComPhone v$name. Update now? (Uses the same app signature — no extra security toggles.)")
                .setPositiveButton("Update") { _, _ ->
                    lifecycleScope.launch { runUpdate(base, name) }
                }
                .setNegativeButton("Later", null)
                .show()
        }
    }

    private suspend fun runUpdate(base: String, label: String) {
        val status = findViewById<TextView>(R.id.status)
        withContext(Dispatchers.Main) { status.text = "Downloading update v$label…" }
        try {
            val apk = File(cacheDir, "updates/ComPhone.apk")
            withContext(Dispatchers.IO) { AppUpdate.downloadApk(base, apk) }
            withContext(Dispatchers.Main) {
                status.text = "Opening installer…"
                AppUpdate.promptInstall(this@ReceiveActivity, apk)
            }
        } catch (e: Exception) {
            withContext(Dispatchers.Main) { status.text = e.message ?: "update failed" }
        }
    }
}
