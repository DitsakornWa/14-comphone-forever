package com.comphone.app

import android.content.Context
import android.content.SharedPreferences
import org.json.JSONArray
import org.json.JSONObject

data class RememberedPeer(val name: String, val host: String, val lastCode: String)

class DeviceStore(ctx: Context) {
    private val prefs: SharedPreferences =
        ctx.getSharedPreferences("comphone_peers", Context.MODE_PRIVATE)

    fun list(): List<RememberedPeer> {
        val raw = prefs.getString("peers", "[]") ?: "[]"
        val arr = JSONArray(raw)
        return (0 until arr.length()).map { i ->
            val o = arr.getJSONObject(i)
            RememberedPeer(o.getString("name"), o.getString("host"), o.optString("lastCode"))
        }
    }

    fun remember(peer: RememberedPeer) {
        val cur = list().filterNot { it.host == peer.host }.toMutableList()
        cur.add(0, peer)
        val arr = JSONArray()
        cur.take(20).forEach {
            arr.put(JSONObject().put("name", it.name).put("host", it.host).put("lastCode", it.lastCode))
        }
        prefs.edit().putString("peers", arr.toString()).apply()
    }
}
