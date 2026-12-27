package com.sannidhya.syncy

import android.content.Context
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import android.util.Base64
import java.security.GeneralSecurityException
import java.security.KeyStore
import java.security.SecureRandom
import javax.crypto.Cipher
import javax.crypto.KeyGenerator
import javax.crypto.SecretKey
import javax.crypto.spec.GCMParameterSpec

private const val STORE = "AndroidKeyStore"
private const val ALIAS = "syncy-access-token"
private const val CIPHER = "AES/GCM/NoPadding"

class AccessToken(context: Context) {
    private val prefs = context.getSharedPreferences("access-token", Context.MODE_PRIVATE)

    fun read(): String = open() ?: create()

    private fun open(): String? {
        val iv = load("iv") ?: return null
        val sealed = load("token") ?: return null
        return try {
            val cipher = Cipher.getInstance(CIPHER)
            cipher.init(Cipher.DECRYPT_MODE, key(), GCMParameterSpec(128, iv))
            String(cipher.doFinal(sealed))
        } catch (_: GeneralSecurityException) {
            null
        }
    }

    private fun create(): String {
        val random = ByteArray(32).also { SecureRandom().nextBytes(it) }
        val token = random.joinToString("") { "%02x".format(it) }
        val cipher = Cipher.getInstance(CIPHER)
        cipher.init(Cipher.ENCRYPT_MODE, key())
        val sealed = cipher.doFinal(token.toByteArray())
        prefs.edit().putString("iv", encode(cipher.iv)).putString("token", encode(sealed)).commit()
        return token
    }

    private fun key(): SecretKey {
        val store = KeyStore.getInstance(STORE).apply { load(null) }
        (store.getKey(ALIAS, null) as? SecretKey)?.let { return it }
        val purposes = KeyProperties.PURPOSE_ENCRYPT or KeyProperties.PURPOSE_DECRYPT
        val spec = KeyGenParameterSpec.Builder(ALIAS, purposes)
            .setBlockModes(KeyProperties.BLOCK_MODE_GCM)
            .setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE)
            .build()
        return KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES, STORE)
            .apply { init(spec) }
            .generateKey()
    }

    private fun load(name: String) = prefs.getString(name, null)?.let { Base64.decode(it, Base64.NO_WRAP) }

    private fun encode(bytes: ByteArray) = Base64.encodeToString(bytes, Base64.NO_WRAP)
}
