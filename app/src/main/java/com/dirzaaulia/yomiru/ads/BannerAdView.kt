package com.dirzaaulia.yomiru.ads

import android.util.Log
import android.widget.FrameLayout
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.viewinterop.AndroidView
import com.google.android.libraries.ads.mobile.sdk.banner.AdSize
import com.google.android.libraries.ads.mobile.sdk.banner.AdView
import com.google.android.libraries.ads.mobile.sdk.banner.BannerAd
import com.google.android.libraries.ads.mobile.sdk.banner.BannerAdRequest
import com.google.android.libraries.ads.mobile.sdk.common.AdLoadCallback
import com.google.android.libraries.ads.mobile.sdk.common.LoadAdError

private const val TAG = "Yomiru_BannerAd"

@Composable
fun BannerAdView(
    modifier: Modifier = Modifier,
    onUpgradeClick: () -> Unit = {},
) {
    val isPro by ProManager.isPro.collectAsState()
    val canRequest by ConsentController.canRequestAds.collectAsState()
    if (isPro) return

    var adFailed by remember { mutableStateOf(false) }
    val context = LocalContext.current

    if (!canRequest || adFailed) {
        FirstPartyFallbackAdCard(
            modifier = modifier,
            onUpgradeClick = onUpgradeClick,
        )
        return
    }

    Box(modifier = modifier.fillMaxWidth(), contentAlignment = Alignment.Center) {
        AndroidView(
            modifier = Modifier.fillMaxWidth(),
            factory = { ctx ->
                val container = FrameLayout(ctx)
                val adView = AdView(ctx)
                container.addView(adView)
                AdMobInitializer.runWhenInitialized(context) {
                    val req = BannerAdRequest.Builder(
                        AdConfiguration.bannerUnitId(),
                        AdSize.BANNER,
                    ).build()
                    adView.loadAd(
                        req,
                        object : AdLoadCallback<BannerAd> {
                            override fun onAdLoaded(ad: BannerAd) {
                                adFailed = false
                                Log.d(TAG, "Banner loaded")
                            }

                            override fun onAdFailedToLoad(adError: LoadAdError) {
                                adFailed = true
                                Log.w(TAG, "Banner load failed: ${adError.message}")
                            }
                        },
                    )
                }
                container
            },
        )
    }
}
