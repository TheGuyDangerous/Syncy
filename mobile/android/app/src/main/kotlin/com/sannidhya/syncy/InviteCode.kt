package com.sannidhya.syncy

import android.graphics.Bitmap
import com.google.zxing.BarcodeFormat
import com.journeyapps.barcodescanner.BarcodeEncoder
import java.io.ByteArrayOutputStream

private const val SIZE = 800

fun drawCode(code: String): ByteArray {
    val picture = BarcodeEncoder().encodeBitmap(code, BarcodeFormat.QR_CODE, SIZE, SIZE)
    return ByteArrayOutputStream().also { picture.compress(Bitmap.CompressFormat.PNG, 100, it) }.toByteArray()
}
