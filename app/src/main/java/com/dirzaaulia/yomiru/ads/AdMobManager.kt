package com.dirzaaulia.yomiru.ads

import android.app.Activity
import android.content.Context
import android.util.Log
import com.google.android.libraries.ads.mobile.sdk.common.AdLoadCallback
import com.google.android.libraries.ads.mobile.sdk.common.AdRequest
import com.google.android.libraries.ads.mobile.sdk.common.FullScreenContentError
import com.google.android.libraries.ads.mobile.sdk.common.LoadAdError
import com.google.android.libraries.ads.mobile.sdk.interstitial.InterstitialAd
import com.google.android.libraries.ads.mobile.sdk.interstitial.InterstitialAdEventCallback

private const val TAG = "Yomiru_AdMob"

/**
 * Unified manager for Interstitial, App Open, and Native preloading — mirroring FootballClips.
 */
class AdMobManager(private val context: Context) {
    private var interstitialAd: InterstitialAd? = null
    private var lastInterstitialTimeMs: Long = 0L
    private var interstitialCooldownUntilMs: Long = 0L
    val appOpenAdManager = AppOpenAdManager(context)

    init {
        ConsentController.registerOnRevokedListener { clearCachedAds() }
        ConsentController.registerOnGrantedListener { warmUpAdsIfConsented() }
        warmUpAdsIfConsented()
    }

    fun warmUpAdsIfConsented() {
        if (!ConsentController.canRequestAds.value || ProManager.isPro.value) return
        AdMobInitializer.initialize(context) {
            loadInterstitial()
            appOpenAdManager.preload()
        }
    }

    fun clearCachedAds() {
        interstitialAd = null
        interstitialCooldownUntilMs = 0L
        appOpenAdManager.clear()
    }

    private fun loadInterstitial() {
        if (!ConsentController.canRequestAds.value || ProManager.isPro.value) return
        if (System.currentTimeMillis() < interstitialCooldownUntilMs) return
        val unitId = AdConfiguration.interstitialUnitId()
        AdMobInitializer.runWhenInitialized(context) {
            InterstitialAd.load(
                AdRequest.Builder(unitId).build(),
                object : AdLoadCallback<InterstitialAd> {
                    override fun onAdLoaded(ad: InterstitialAd) {
                        interstitialAd = ad
                        interstitialCooldownUntilMs = 0L
                        Log.d(TAG, "Interstitial loaded")
                    }

                    override fun onAdFailedToLoad(adError: LoadAdError) {
                        interstitialAd = null
                        interstitialCooldownUntilMs =
                            System.currentTimeMillis() + AdConfiguration.INTERSTITIAL_RETRY_COOLDOWN_MS
                        Log.w(TAG, "Interstitial load failed: ${adError.message}")
                    }
                },
            )
        }
    }

    fun showInterstitialIfReady(activity: Activity?, onDone: () -> Unit) {
        if (activity == null || !ConsentController.canRequestAds.value || ProManager.isPro.value) {
            onDone()
            return
        }
        val now = System.currentTimeMillis()
        val cooldownPassed = now - lastInterstitialTimeMs >= AdConfiguration.INTERSTITIAL_COOLDOWN_MS
        val ad = interstitialAd
        if (ad == null || !cooldownPassed) {
            if (ad == null) loadInterstitial()
            onDone()
            return
        }
        ad.adEventCallback = object : InterstitialAdEventCallback {
            override fun onAdDismissedFullScreenContent() {
                interstitialAd = null
                lastInterstitialTimeMs = System.currentTimeMillis()
                loadInterstitial()
                onDone()
            }

            override fun onAdFailedToShowFullScreenContent(fullScreenContentError: FullScreenContentError) {
                interstitialAd = null
                loadInterstitial()
                onDone()
            }
        }
        ad.show(activity)
    }
}
