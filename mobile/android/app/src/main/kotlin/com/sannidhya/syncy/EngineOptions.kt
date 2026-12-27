package com.sannidhya.syncy

import android.content.Context
import android.os.Build
import android.provider.Settings
import java.io.File

fun engineOptions(context: Context): Map<String, String> = mapOf(
    "data_dir" to File(context.noBackupFilesDir, "engine").path,
    "device_name" to (Settings.Global.getString(context.contentResolver, "device_name") ?: Build.MODEL),
    "token" to AccessToken(context).read(),
)
