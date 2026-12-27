package com.sannidhya.syncy

import android.content.Intent
import com.google.zxing.integration.android.IntentIntegrator
import io.flutter.embedding.android.FlutterActivity
import io.flutter.embedding.engine.FlutterEngine
import io.flutter.plugin.common.MethodCall
import io.flutter.plugin.common.MethodChannel

class MainActivity : FlutterActivity() {
    private val fileAccess by lazy { FileAccess(this) }
    private val localSearch by lazy { LocalSearch(this) }
    private var scan: MethodChannel.Result? = null

    override fun configureFlutterEngine(flutterEngine: FlutterEngine) {
        super.configureFlutterEngine(flutterEngine)
        MethodChannel(flutterEngine.dartExecutor.binaryMessenger, "syncy/phone")
            .setMethodCallHandler(::answer)
    }

    private fun answer(call: MethodCall, result: MethodChannel.Result) {
        when (call.method) {
            "engineOptions" -> result.success(engineOptions(this))
            "hasFileAccess" -> result.success(fileAccess.granted())
            "askFileAccess" -> result.success(fileAccess.ask())
            "storageFolder" -> result.success(fileAccess.storageFolder())
            "drawCode" -> result.success(drawCode(call.arguments as String))
            "scanCode" -> startScan(result)
            else -> result.notImplemented()
        }
    }

    private fun startScan(result: MethodChannel.Result) {
        scan?.success(null)
        scan = result
        IntentIntegrator(this)
            .setDesiredBarcodeFormats(IntentIntegrator.QR_CODE)
            .setPrompt("Point the camera at the invite code of the other device")
            .setBeepEnabled(false)
            .setOrientationLocked(false)
            .initiateScan()
    }

    @Deprecated("Deprecated in Java")
    override fun onActivityResult(requestCode: Int, resultCode: Int, data: Intent?) {
        super.onActivityResult(requestCode, resultCode, data)
        val found = IntentIntegrator.parseActivityResult(requestCode, resultCode, data) ?: return
        scan?.success(found.contents)
        scan = null
    }

    override fun onStart() {
        super.onStart()
        localSearch.start()
    }

    override fun onStop() {
        localSearch.stop()
        super.onStop()
    }
}
