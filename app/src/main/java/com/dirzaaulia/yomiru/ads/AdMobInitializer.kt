package com.dirzaaulia.yomiru.ads

import android.content.Context
import android.os.Handler
import android.os.Looper
import android.util.Log
import com.dirzaaulia.yomiru.BuildConfig
import com.google.android.libraries.ads.mobile.sdk.MobileAds
import com.google.android.libraries.ads.mobile.sdk.initialization.InitializationConfig
import java.util.concurrent.CopyOnWriteArrayList
import java.util.concurrent.atomic.AtomicBoolean

private const val TAG = "Yomiru_AdMobInit"

object AdMobInitializer {
    private val isInitialized = AtomicBoolean(false)
    private val isInitializing = AtomicBoolean(false)
    private val pendingCallbacks = CopyOnWriteArrayList<() -> Unit>()
    private val mainHandler = Handler(Looper.getMainLooper())

    fun initialize(context: Context, onReady: () -> Unit = {}) {
        if (isInitialized.get()) {
            mainHandler.post(onReady)
            return
        }
        pendingCallbacks.add(onReady)
        if (!isInitializing.compareAndSet(false, true)) return

        val appContext = context.applicationContext
        val appId = if (BuildConfig.DEBUG) {
            "ca-app-pub-3940256099942544~3347511713"
        } else {
            "ca-app-pub-3940256099942544~3347511713"
        }
        runCatching {
            val config = InitializationConfig.Builder(appId).build()
            MobileAds.initialize(appContext, config) {
                isInitialized.set(true)
                isInitializing.set(false)
                Log.d(TAG, "AdMob Next-Gen SDK initialized")
                val callbacks = pendingCallbacks.toList()
                pendingCallbacks.clear()
                mainHandler.post { callbacks.forEach { it() } }
            }
        }.onFailure { err ->
            isInitializing.set(false)
            Log.w(TAG, "AdMob init skipped: ${err.message}")
        }
    }

    fun runWhenInitialized(context: Context, block: () -> Unit) {
        if (isInitialized.get()) {
            mainHandler.post(block)
        } else {
            initialize(context, block)
        }
    }
}
