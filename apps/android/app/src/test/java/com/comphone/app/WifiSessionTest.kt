package com.comphone.app

import com.comphone.app.session.SessionHttpServer
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class WifiSessionTest {
    @Test
    fun tunnelUsesTheBundledCertificateFile() {
        val env = QuickTunnel.environmentFor("/data/cache", listOf("8.8.8.8"), "/data/cache/cacert.pem")
        assertEquals("/data/cache/cacert.pem", env["SSL_CERT_FILE"])
        assertEquals("8.8.8.8", env["COMPHONE_DNS"])
    }

    @Test
    fun checkedBoxAsksForTheInternetLink() {
        assertTrue(WifiSession.wantsInternetLink(true))
        assertFalse(WifiSession.wantsInternetLink(false))
    }

    @Test
    fun aShortCodeIsEasyToType() {
        assertEquals("http://192.168.43.1/K7-M2", SessionHttpServer.format("192.168.43.1", 80, "k7m2"))
        assertEquals("192.168.43.1/K7-M2", SessionHttpServer.typeable("http://192.168.43.1/K7-M2"))
        assertTrue(SessionHttpServer.isJoinCode("K7-M2"))
    }

    @Test
    fun anEmptyWindowsFileIsNotAProgram() {
        val empty = java.io.File.createTempFile("comphone", ".exe")
        empty.writeBytes(byteArrayOf())
        assertFalse(SessionHttpServer.isRealWindowsProgram(empty))
        empty.delete()
    }

    @Test
    fun homeSessionStaysOnTheLocalAddress() {
        val local = "http://192.168.1.20:8765/AB2CDE"
        assertEquals(local, WifiSession.primaryJoinURL(local, null, false))
    }

    @Test
    fun blockedSessionUsesTheHttpsLink() {
        val local = "http://192.168.1.20:8765/AB2CDE"
        val got = WifiSession.primaryJoinURL(local, "https://phone.trycloudflare.com", true)
        assertEquals("https://phone.trycloudflare.com/AB2CDE", got)
    }

    @Test
    fun blockedSessionWithoutATunnelDoesNotPublishALocalAddress() {
        assertNull(WifiSession.primaryJoinURL("http://10.0.0.2:8765/AB2CDE", null, true))
        assertNull(WifiSession.primaryJoinURL("http://10.0.0.2:8765/AB2CDE", "http://10.0.0.2:8765", true))
    }

    @Test
    fun apiHostIsNotAJoinAddress() {
        assertNull(WifiSession.publishedTunnelURL("requesting https://api.trycloudflare.com"))
        assertEquals(
            "https://abc.trycloudflare.com",
            WifiSession.publishedTunnelURL("log https://abc.trycloudflare.com/"),
        )
    }

    @Test
    fun loopbackDnsIsReplaced() {
        val got = WifiSession.tunnelDNS(listOf("::1", "127.0.0.1"))
        assertFalse(got.any { it == "::1" || it.startsWith("127.") })
        assertEquals("8.8.8.8", got[0])
        assertTrue(got.contains("1.1.1.1"))
    }

    @Test
    fun phoneDnsIsKeptBeforePublicFallbacks() {
        val got = WifiSession.tunnelDNS(listOf("10.8.0.1", "::1"))
        assertEquals("10.8.0.1", got[0])
        assertFalse(got.contains("::1"))
        assertTrue(got.contains("8.8.8.8"))
    }

    @Test
    fun chulaIsBlockedAndHomeIsNot() {
        assertTrue(WifiSession.looksLockedCampus("ChulaWiFi"))
        assertFalse(WifiSession.looksLockedCampus("HomeNet"))
        assertFalse(WifiSession.looksLockedCampus(""))
    }
}
