package com.sannidhya.syncy

import android.Manifest.permission.READ_EXTERNAL_STORAGE
import android.Manifest.permission.WRITE_EXTERNAL_STORAGE
import android.app.Activity
import android.content.Intent
import android.content.pm.PackageManager.PERMISSION_GRANTED
import android.net.Uri
import android.os.Build
import android.os.Environment
import android.provider.Settings

class FileAccess(private val activity: Activity) {
    private val permissions = arrayOf(READ_EXTERNAL_STORAGE, WRITE_EXTERNAL_STORAGE)
    private var asked = false

    @Suppress("DEPRECATION")
    fun storageFolder(): String = Environment.getExternalStorageDirectory().path

    fun granted(): Boolean {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) return Environment.isExternalStorageManager()
        return permissions.all { activity.checkSelfPermission(it) == PERMISSION_GRANTED }
    }

    fun ask() {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) {
            openSettings(Settings.ACTION_MANAGE_APP_ALL_FILES_ACCESS_PERMISSION)
        } else if (asked && permissions.none(activity::shouldShowRequestPermissionRationale)) {
            openSettings(Settings.ACTION_APPLICATION_DETAILS_SETTINGS)
        } else {
            asked = true
            activity.requestPermissions(permissions, 1)
        }
    }

    private fun openSettings(page: String) {
        activity.startActivity(Intent(page, Uri.fromParts("package", activity.packageName, null)))
    }
}
