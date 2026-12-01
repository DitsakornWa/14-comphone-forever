package com.comphone.app.crypto

import java.security.MessageDigest
import javax.crypto.Cipher
import javax.crypto.Mac
import javax.crypto.spec.GCMParameterSpec
import javax.crypto.spec.SecretKeySpec
import android.util.Base64
import javax.crypto.spec.SecretKeySpec as SK

object ComPhoneCrypto {
    private const val NONCE = 12

    fun deriveKey(joinCode: String): ByteArray {
        // HKDF-SHA256 matching Go: secret=code, salt=comphone-v1, info=session-key
        val prk = hkdfExtract("comphone-v1".toByteArray(), joinCode.toByteArray())
        return hkdfExpand(prk, "session-key".toByteArray(), 32)
    }

    fun encrypt(key: ByteArray, plain: ByteArray): ByteArray {
        val nonce = ByteArray(NONCE).also { java.security.SecureRandom().nextBytes(it) }
        val cipher = Cipher.getInstance("AES/GCM/NoPadding")
        cipher.init(Cipher.ENCRYPT_MODE, SecretKeySpec(key, "AES"), GCMParameterSpec(128, nonce))
        val ct = cipher.doFinal(plain)
        return nonce + ct
    }

    fun decrypt(key: ByteArray, blob: ByteArray): ByteArray {
        require(blob.size > NONCE)
        val nonce = blob.copyOfRange(0, NONCE)
        val ct = blob.copyOfRange(NONCE, blob.size)
        val cipher = Cipher.getInstance("AES/GCM/NoPadding")
        cipher.init(Cipher.DECRYPT_MODE, SecretKeySpec(key, "AES"), GCMParameterSpec(128, nonce))
        return cipher.doFinal(ct)
    }

    fun proofToken(joinCode: String): String {
        val key = deriveKey(joinCode)
        val md = MessageDigest.getInstance("SHA-256")
        md.update(key)
        md.update("proof".toByteArray())
        val mac = md.digest().copyOfRange(0, 16)
        return Base64.encodeToString(mac, Base64.URL_SAFE or Base64.NO_WRAP or Base64.NO_PADDING)
    }

    private fun hkdfExtract(salt: ByteArray, ikm: ByteArray): ByteArray {
        val mac = Mac.getInstance("HmacSHA256")
        mac.init(SK(if (salt.isEmpty()) ByteArray(32) else salt, "HmacSHA256"))
        return mac.doFinal(ikm)
    }

    private fun hkdfExpand(prk: ByteArray, info: ByteArray, len: Int): ByteArray {
        val mac = Mac.getInstance("HmacSHA256")
        mac.init(SK(prk, "HmacSHA256"))
        val out = ByteArray(len)
        var t = ByteArray(0)
        var offset = 0
        var counter: Byte = 1
        while (offset < len) {
            mac.reset()
            mac.update(t)
            mac.update(info)
            mac.update(counter)
            t = mac.doFinal()
            val copy = minOf(t.size, len - offset)
            System.arraycopy(t, 0, out, offset, copy)
            offset += copy
            counter++
        }
        return out
    }
}
