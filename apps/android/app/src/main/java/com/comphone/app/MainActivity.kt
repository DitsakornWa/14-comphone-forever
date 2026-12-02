package com.comphone.app

import android.Manifest
import android.content.Intent
import android.content.pm.PackageManager
import android.graphics.Bitmap
import android.graphics.Color
import android.net.Uri
import android.net.wifi.WifiManager
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.view.View
import android.widget.Button
import android.widget.CheckBox
import android.widget.ImageView
import android.widget.TextView
import androidx.activity.result.contract.ActivityResultContracts
import androidx.appcompat.app.AppCompatActivity
import androidx.core.content.ContextCompat
import androidx.core.content.FileProvider
import com.comphone.app.session.SessionHttpServer
import com.google.zxing.BarcodeFormat
import com.google.zxing.qrcode.QRCodeWriter
import java.io.File
import java.io.FileOutputStream

class MainActivity : AppCompatActivity() {
    private val paths = mutableListOf<String>()
    private val handler = Handler(Looper.getMainLooper())
    private var awaitingSession = false

    private val askWifi =
        registerForActivityResult(ActivityResultContracts.RequestMultiplePermissions()) {
            maybeWarnPublicWifi()
        }

    private val pick =
        registerForActivityResult(ActivityResultContracts.OpenMultipleDocuments()) { uris ->
            paths.clear()
            uris.forEach { uri ->
                copyUriToCache(uri)?.let { paths.add(it) }
            }
            findViewById<TextView>(R.id.fileList).text =
                paths.joinToString("\n") { File(it).name }
            findViewById<Button>(R.id.start).isEnabled = paths.isNotEmpty()
        }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContentView(R.layout.activity_main)

        findViewById<Button>(R.id.pick).setOnClickListener {
            pick.launch(arrayOf("*/*"))
        }
        findViewById<Button>(R.id.start).setOnClickListener { startSharing() }
        findViewById<Button>(R.id.stop).setOnClickListener { stopSharing() }
        findViewById<Button>(R.id.receive).setOnClickListener {
            startActivity(Intent(this, ReceiveActivity::class.java))
        }

        if (needsWifiPermission()) {
            askWifi.launch(
                arrayOf(Manifest.permission.ACCESS_FINE_LOCATION, Manifest.permission.ACCESS_COARSE_LOCATION),
            )
        } else {
            maybeWarnPublicWifi()
        }
        handleShareIntent(intent)
        pollStatus()
        checkUpdate()
    }

    private fun checkUpdate() {
        val link = findViewById<TextView>(R.id.github)
        val status = findViewById<TextView>(R.id.updateStatus)
        val button = findViewById<Button>(R.id.downloadUpdate)
        link.text = GithubUpdate.page
        link.setOnClickListener {
            startActivity(Intent(Intent.ACTION_VIEW, Uri.parse(GithubUpdate.page)))
        }
        status.text = "Checking GitHub…"
        Thread {
            try {
                val current = packageManager.getPackageInfo(packageName, 0).versionName ?: ""
                val release = GithubUpdate.fetchLatest()
                runOnUiThread {
                    if (!GithubUpdate.isNewer(current, release.version)) {
                        status.text = "This program is the current release."
                        return@runOnUiThread
                    }
                    status.text = "Version ${release.version} is on GitHub. The download is the Android package from that release."
                    button.visibility = View.VISIBLE
                    button.setOnClickListener { downloadAndInstall(release) }
                }
            } catch (_: GithubUpdate.NoRelease) {
                runOnUiThread { status.text = "GitHub has no release yet." }
            } catch (_: Exception) {
                runOnUiThread { status.text = "The update check could not reach GitHub." }
            }
        }.start()
    }

    private fun downloadAndInstall(release: GithubUpdate.Release) {
        val status = findViewById<TextView>(R.id.updateStatus)
        val button = findViewById<Button>(R.id.downloadUpdate)
        button.isEnabled = false
        status.text = "Downloading the Android package…"
        Thread {
            try {
                val dest = File(cacheDir, "updates/ComPhone.apk")
                GithubUpdate.download(release.apkUrl, dest)
                val uri = FileProvider.getUriForFile(this, "$packageName.fileprovider", dest)
                val intent = Intent(Intent.ACTION_VIEW).apply {
                    setDataAndType(uri, "application/vnd.android.package-archive")
                    addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)
                }
                runOnUiThread {
                    button.isEnabled = true
                    startActivity(intent)
                }
            } catch (_: Exception) {
                runOnUiThread {
                    button.isEnabled = true
                    status.text = "The download did not finish."
                }
            }
        }.start()
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        handleShareIntent(intent)
    }

    private fun handleShareIntent(intent: Intent?) {
        if (intent == null) return
        val list = mutableListOf<Uri>()
        when (intent.action) {
            Intent.ACTION_SEND -> intent.getParcelableExtra<Uri>(Intent.EXTRA_STREAM)?.let { list.add(it) }
            Intent.ACTION_SEND_MULTIPLE -> {
                intent.getParcelableArrayListExtra<Uri>(Intent.EXTRA_STREAM)?.let { list.addAll(it) }
            }
        }
        if (list.isEmpty()) return
        paths.clear()
        list.forEach { copyUriToCache(it)?.let { p -> paths.add(p) } }
        findViewById<TextView>(R.id.fileList).text = paths.joinToString("\n") { File(it).name }
        findViewById<Button>(R.id.start).isEnabled = paths.isNotEmpty()
    }

    private fun copyUriToCache(uri: Uri): String? {
        return try {
            val name = contentResolver.query(uri, null, null, null, null)?.use { c ->
                val idx = c.getColumnIndex(android.provider.OpenableColumns.DISPLAY_NAME)
                if (c.moveToFirst() && idx >= 0) c.getString(idx) else "file.bin"
            } ?: "file.bin"
            val out = File(cacheDir, "send_${System.currentTimeMillis()}_$name")
            contentResolver.openInputStream(uri)?.use { input ->
                FileOutputStream(out).use { output -> input.copyTo(output) }
            }
            out.absolutePath
        } catch (_: Exception) {
            null
        }
    }

    private fun startSharing() {
        maybeWarnPublicWifi()
        val useNet = WifiSession.wantsInternetLink(findViewById<CheckBox>(R.id.internet).isChecked)
        val i = Intent(this, SessionService::class.java).apply {
            action = SessionService.ACTION_START
            putStringArrayListExtra(SessionService.EXTRA_PATHS, ArrayList(paths))
            putExtra(SessionService.EXTRA_INTERNET, useNet)
        }
        awaitingSession = true
        findViewById<Button>(R.id.start).apply {
            isEnabled = false
            text = if (useNet) "Starting Internet link…" else "Start session"
        }
        ContextCompat.startForegroundService(this, i)
    }

    private fun stopSharing() {
        startService(Intent(this, SessionService::class.java).apply {
            action = SessionService.ACTION_STOP
        })
        findViewById<TextView>(R.id.code).text = ""
        findViewById<TextView>(R.id.url).text = ""
        findViewById<TextView>(R.id.pcHint).apply {
            text = ""
            visibility = View.GONE
        }
        findViewById<ImageView>(R.id.qr).visibility = View.GONE
        findViewById<Button>(R.id.stop).visibility = View.GONE
        awaitingSession = false
        findViewById<Button>(R.id.start).apply {
            text = "Start session"
            isEnabled = paths.isNotEmpty()
        }
    }

    private fun refreshSessionUi() {
        val code = SessionService.joinCode ?: return
        val url = SessionService.primaryUrl ?: return
        findViewById<TextView>(R.id.code).text = SessionHttpServer.pathCode(code)
        findViewById<TextView>(R.id.url).text = SessionHttpServer.typeable(url)
        findViewById<TextView>(R.id.pcHint).apply {
            text = "Type the address, then the code. A browser adds http for a plain address."
            visibility = View.VISIBLE
        }
        findViewById<Button>(R.id.stop).visibility = View.VISIBLE
        findViewById<ImageView>(R.id.qr).apply {
            setImageBitmap(qrBitmap(url))
            visibility = View.VISIBLE
        }
    }

    private fun pollStatus() {
        handler.postDelayed({
            val start = findViewById<Button>(R.id.start)
            when {
                SessionService.running -> {
                    awaitingSession = false
                    refreshSessionUi()
                    start.text = "Start session"
                    start.isEnabled = false
                }
                awaitingSession || SessionService.starting -> {
                    start.isEnabled = false
                    if (!SessionService.starting && !SessionService.lastError.isNullOrBlank()) {
                        awaitingSession = false
                        findViewById<TextView>(R.id.warn).apply {
                            text = SessionService.lastError
                            visibility = View.VISIBLE
                        }
                        start.text = "Start session"
                        start.isEnabled = paths.isNotEmpty()
                    }
                }
                else -> {
                    val err = SessionService.lastError
                    if (!err.isNullOrBlank()) {
                        findViewById<TextView>(R.id.warn).apply {
                            text = err
                            visibility = View.VISIBLE
                        }
                    }
                    start.text = "Start session"
                    start.isEnabled = paths.isNotEmpty()
                }
            }
            pollStatus()
        }, 1000)
    }

    private fun needsWifiPermission(): Boolean {
        return ContextCompat.checkSelfPermission(this, Manifest.permission.ACCESS_FINE_LOCATION) !=
            PackageManager.PERMISSION_GRANTED
    }

    @Suppress("DEPRECATION")
    private fun currentSsid(): String {
        val wm = applicationContext.getSystemService(WIFI_SERVICE) as WifiManager
        val raw = wm.connectionInfo?.ssid?.trim('"') ?: return ""
        if (raw.equals("<unknown ssid>", ignoreCase = true) || raw == "0x") return ""
        return raw
    }

    private fun maybeWarnPublicWifi() {
        val ssid = currentSsid()
        val warn = findViewById<TextView>(R.id.warn)
        val needles = listOf("guest", "public", "free wifi", "freewifi", "airport", "hotel", "cafe")
        when {
            WifiSession.looksLockedCampus(ssid) -> {
                warn.text =
                    "Campus Wi‑Fi often blocks phone↔PC. This session uses Internet link so the other device can open the QR."
                warn.visibility = View.VISIBLE
            }
            needles.any { ssid.lowercase().contains(it) } -> {
                warn.text =
                    "This Wi‑Fi looks public/guest-like. Prefer a hotspot you control."
                warn.visibility = View.VISIBLE
            }
            else -> warn.visibility = View.GONE
        }
    }

    private fun qrBitmap(text: String): Bitmap {
        val bits = QRCodeWriter().encode(text, BarcodeFormat.QR_CODE, 512, 512)
        val bmp = Bitmap.createBitmap(512, 512, Bitmap.Config.RGB_565)
        for (x in 0 until 512) {
            for (y in 0 until 512) {
                bmp.setPixel(x, y, if (bits[x, y]) Color.BLACK else Color.WHITE)
            }
        }
        return bmp
    }
}
