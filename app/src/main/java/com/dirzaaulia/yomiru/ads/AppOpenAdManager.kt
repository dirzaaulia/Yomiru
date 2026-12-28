package com.dirzaaulia.yomiru.ads

import android.app.Activity
import android.content.Context
import android.util.Log
import com.google.android.libraries.ads.mobile.sdk.appopen.AppOpenAd
import com.google.android.libraries.ads.mobile.sdk.appopen.AppOpenAdEventCallback
import com.google.android.libraries.ads.mobile.sdk.common.AdLoadCallback
import com.google.android.libraries.ads.mobile.sdk.common.AdRequest
import com.google.android.libraries.ads.mobile.sdk.common.FullScreenContentError
import com.google.android.libraries.ads.mobile.sdk.common.LoadAdError

private const val TAG = "Yomiru_AppOpen"

class AppOpenAdManager(private val context: Context) {
    private var appOpenAd: AppOpenAd? = null
    private var loadTimeMs: Long = 0L
    private var lastShownMs: Long = 0L
    private var isLoading: Boolean = false
    private var isShowing: Boolean = false

    fun clear() {
        appOpenAd = null
        loadTimeMs = 0L
        isLoading = false
        isShowing = false
    }

    fun preload() {
        if (!ConsentController.canRequestAds.value || ProManager.isPro.value) {
            clear()
            return
        }
        val unitId = AdConfiguration.appOpenUnitId()
        if (unitId.isBlank() || isLoading || isAdValid()) return
        isLoading = true
        AdMobInitializer.runWhenInitialized(context) {
            AppOpenAd.load(
                AdRequest.Builder(unitId).build(),
                object : AdLoadCallback<AppOpenAd> {
                    override fun onAdLoaded(ad: AppOpenAd) {
                        appOpenAd = ad
                        loadTimeMs = System.currentTimeMillis()
                        isLoading = false
                        Log.d(TAG, "App Open ad loaded")
                    }

                    override fun onAdFailedToLoad(adError: LoadAdError) {
                        isLoading = false
                        Log.w(TAG, "App Open ad load failed: ${adError.message}")
                    }
                },
            )
        }
    }

    fun showIfAvailable(activity: Activity, onDone: () -> Unit = {}) {
        if (!ConsentController.canRequestAds.value || ProManager.isPro.value) {
            clear()
            onDone()
            return
        }
        val cooldownPassed = System.currentTimeMillis() - lastShownMs >= AdConfiguration.APP_OPEN_COOLDOWN_MS
        val ad = appOpenAd
        if (isShowing || !cooldownPassed || ad == null || !isAdValid()) {
            if (!isAdValid()) {
                appOpenAd = null
                preload()
            }
            onDone()
            return
        }
        isShowing = true
        ad.adEventCallback = object : AppOpenAdEventCallback {
            override fun onAdDismissedFullScreenContent() {
                isShowing = false
                appOpenAd = null
                lastShownMs = System.currentTimeMillis()
                preload()
                onDone()
            }

            override fun onAdFailedToShowFullScreenContent(fullScreenContentError: FullScreenContentError) {
                isShowing = false
                appOpenAd = null
                preload()
                onDone()
            }
        }
        ad.show(activity)
    }

    private fun isAdValid(): Boolean =
        appOpenAd != null && (System.currentTimeMillis() - loadTimeMs < AdConfiguration.APP_OPEN_EXPIRATION_MS)
}
