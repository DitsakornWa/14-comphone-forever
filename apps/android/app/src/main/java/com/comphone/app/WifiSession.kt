package com.comphone.app

object WifiSession {
    private val campus = listOf(
        "chula",
        "chulawifi",
        "eduroam",
        "university",
        "campus",
        "cuwifi",
        "cu-wifi",
    )
    private val tunnelURL = Regex("https://[a-zA-Z0-9.-]+\\.trycloudflare\\.com")

    /**
     * DNS servers for the tunnel program. Loopback addresses are dropped
     * because Android's local resolver is not a DNS server the program can use.
     */
    fun tunnelDNS(servers: List<String>): List<String> {
        val out = mutableListOf<String>()
        for (raw in servers) {
            val host = raw.trim().substringBefore('%')
            if (host.isEmpty() || isLoopback(host)) continue
            if (host !in out) out.add(host)
        }
        for (fallback in listOf("8.8.8.8", "1.1.1.1")) {
            if (fallback !in out) out.add(fallback)
        }
        return out
    }

    private fun isLoopback(host: String): Boolean {
        return host == "::1" || host == "0:0:0:0:0:0:0:1" || host.startsWith("127.")
    }

    /** The checkbox alone. A Wi-Fi name does not turn the link on or off. */
    fun wantsInternetLink(boxChecked: Boolean): Boolean = boxChecked

    fun looksLockedCampus(ssid: String): Boolean {
        val name = ssid.trim().lowercase()
        if (name.isEmpty() || name == "<unknown ssid>") return false
        return campus.any { name.contains(it) }
    }

    /** A published quick-tunnel host. The api host is not a join address. */
    fun publishedTunnelURL(line: String): String? {
        return tunnelURL.findAll(line)
            .map { it.value.lowercase().trimEnd('/') }
            .firstOrNull { it != "https://api.trycloudflare.com" }
    }

    /**
     * Join URL for this session. A tunnel session returns null when there is
     * no https base, so the caller does not publish a local address.
     */
    fun primaryJoinURL(localURL: String, publicBase: String?, needTunnel: Boolean): String? {
        if (!needTunnel) return localURL
        val base = publicBase?.trim()?.trimEnd('/') ?: return null
        if (!base.startsWith("https://")) return null
        val code = localURL.substringAfterLast('/').trim()
        if (code.isEmpty()) return null
        return "$base/$code"
    }
}
