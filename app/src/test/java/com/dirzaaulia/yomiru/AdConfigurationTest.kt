package com.dirzaaulia.yomiru

import com.dirzaaulia.yomiru.ads.AdConfiguration
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class AdConfigurationTest {
    @Test
    fun debugCooldownsMatchFootballClipsGuardrails() {
        assertEquals(3 * 60 * 1000L, AdConfiguration.INTERSTITIAL_COOLDOWN_MS)
        assertEquals(60 * 1000L, AdConfiguration.INTERSTITIAL_RETRY_COOLDOWN_MS)
        assertEquals(4 * 60 * 60 * 1000L, AdConfiguration.APP_OPEN_EXPIRATION_MS)
        assertEquals(10 * 60 * 1000L, AdConfiguration.APP_OPEN_COOLDOWN_MS)
    }

    @Test
    fun debugAdUnitIdsUseOfficialGoogleTestPrefix() {
        assertTrue(AdConfiguration.bannerUnitId().startsWith("ca-app-pub-3940256099942544/"))
        assertTrue(AdConfiguration.interstitialUnitId().startsWith("ca-app-pub-3940256099942544/"))
        assertTrue(AdConfiguration.nativeUnitId().startsWith("ca-app-pub-3940256099942544/"))
        assertTrue(AdConfiguration.appOpenUnitId().startsWith("ca-app-pub-3940256099942544/"))
    }
}
