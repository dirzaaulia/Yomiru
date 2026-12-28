package com.dirzaaulia.yomiru.ads

import com.dirzaaulia.yomiru.BuildConfig

/**
 * Centralized ad unit IDs and cooldowns matching FootballClips' AdMob Next-Gen setup.
 * Debug builds strictly use Google's official test ad unit IDs.
 */
object AdConfiguration {
    const val TEST_BANNER_AD_UNIT_ID = "ca-app-pub-3940256099942544/9214589741"
    const val TEST_INTERSTITIAL_AD_UNIT_ID = "ca-app-pub-3940256099942544/1033173712"
    const val TEST_NATIVE_AD_UNIT_ID = "ca-app-pub-3940256099942544/2247696110"
    const val TEST_APP_OPEN_AD_UNIT_ID = "ca-app-pub-3940256099942544/9257395921"

    const val INTERSTITIAL_COOLDOWN_MS = 3 * 60 * 1000L
    const val INTERSTITIAL_RETRY_COOLDOWN_MS = 60 * 1000L
    const val APP_OPEN_EXPIRATION_MS = 4 * 60 * 60 * 1000L
    const val APP_OPEN_COOLDOWN_MS = 10 * 60 * 1000L

    fun bannerUnitId(): String =
        if (BuildConfig.DEBUG || BuildConfig.ADMOB_BANNER_ID.isBlank()) TEST_BANNER_AD_UNIT_ID
        else BuildConfig.ADMOB_BANNER_ID

    fun interstitialUnitId(): String =
        if (BuildConfig.DEBUG || BuildConfig.ADMOB_INTERSTITIAL_ID.isBlank()) TEST_INTERSTITIAL_AD_UNIT_ID
        else BuildConfig.ADMOB_INTERSTITIAL_ID

    fun nativeUnitId(): String =
        if (BuildConfig.DEBUG || BuildConfig.ADMOB_NATIVE_ID.isBlank()) TEST_NATIVE_AD_UNIT_ID
        else BuildConfig.ADMOB_NATIVE_ID

    fun appOpenUnitId(): String =
        if (BuildConfig.DEBUG || BuildConfig.ADMOB_APP_OPEN_ID.isBlank()) TEST_APP_OPEN_AD_UNIT_ID
        else BuildConfig.ADMOB_APP_OPEN_ID
}
