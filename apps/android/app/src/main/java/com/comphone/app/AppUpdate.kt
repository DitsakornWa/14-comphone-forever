package com.comphone.app

import android.content.Context
import android.content.Intent
import android.os.Build
import androidx.core.content.FileProvider
import okhttp3.OkHttpClient
import okhttp3.Request
import org.json.JSONObject
import java.io.File

object AppUpdate {
    private val client = OkHttpClient()

    fun localVersionCode(context: Context): Int {
        val pkg = context.packageManager.getPackageInfo(context.packageName, 0)
        return if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.P) {
            pkg.longVersionCode.toInt()
        } else {
            @Suppress("DEPRECATION")
            pkg.versionCode
        }
    }

    fun hostAndroidVersion(sessionJson: JSONObject): Int {
        val install = sessionJson.optJSONObject("install")
        if (install != null && install.has("androidVersionCode")) {
            return install.optInt("androidVersionCode", 0)
        }
        return sessionJson.optJSONObject("host")?.optInt("versionCode", 0) ?: 0
    }

    fun hostAndroidName(sessionJson: JSONObject): String {
        val install = sessionJson.optJSONObject("install")
        if (install != null) {
            return install.optString("androidVersionName", "")
        }
        return sessionJson.optJSONObject("host")?.optString("versionName", "") ?: ""
    }

    suspend fun fetchSession(base: String): JSONObject {
        val req = Request.Builder().url("$base/api/session").get().build()
        client.newCall(req).execute().use { res ->
            val body = res.body?.string() ?: "{}"
            return JSONObject(body)
        }
    }

    fun downloadApk(base: String, dest: File) {
        val req = Request.Builder().url("$base/install/android").get().build()
        client.newCall(req).execute().use { res ->
            if (!res.isSuccessful) throw IllegalStateException("APK not available on sender")
            dest.parentFile?.mkdirs()
            dest.writeBytes(res.body?.bytes() ?: throw IllegalStateException("empty APK"))
        }
    }

    fun promptInstall(context: Context, apk: File) {
        val uri = FileProvider.getUriForFile(context, "${context.packageName}.fileprovider", apk)
        val intent = Intent(Intent.ACTION_VIEW).apply {
            setDataAndType(uri, "application/vnd.android.package-archive")
            addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)
            addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
        }
        context.startActivity(intent)
    }
}
