package com.sannidhya.syncy

import android.content.Context
import android.net.wifi.WifiManager

class LocalSearch(context: Context) {
    private val lock = (context.applicationContext.getSystemService(Context.WIFI_SERVICE) as WifiManager)
        .createMulticastLock("syncy")
        .apply { setReferenceCounted(false) }

    fun start() = lock.acquire()

    fun stop() {
        if (lock.isHeld) lock.release()
    }
}
