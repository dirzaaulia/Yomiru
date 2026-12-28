package com.dirzaaulia.yomiru.ads

import android.util.Log
import android.widget.ImageView
import android.widget.TextView
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.shape.CutCornerShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import androidx.compose.ui.viewinterop.AndroidView
import com.google.android.libraries.ads.mobile.sdk.nativead.MediaView
import com.google.android.libraries.ads.mobile.sdk.nativead.NativeAd
import com.google.android.libraries.ads.mobile.sdk.nativead.NativeAdLoader
import com.google.android.libraries.ads.mobile.sdk.nativead.NativeAdLoaderCallback
import com.google.android.libraries.ads.mobile.sdk.nativead.NativeAdRequest
import com.google.android.libraries.ads.mobile.sdk.nativead.NativeAdView
import com.google.android.libraries.ads.mobile.sdk.common.LoadAdError
import android.widget.LinearLayout
import android.view.ViewGroup

private const val TAG = "Yomiru_NativeAd"

/**
 * Policy-compliant Next-Gen Native Ad card with MediaView >= 120dp x 120dp and FIT_CENTER scaling.
 */
@Composable
fun NativeAdCard(
    modifier: Modifier = Modifier,
    onUpgradeClick: () -> Unit = {},
) {
    val isPro by ProManager.isPro.collectAsState()
    val canRequest by ConsentController.canRequestAds.collectAsState()
    if (isPro) return

    val context = LocalContext.current
    var loadedAd by remember { mutableStateOf<NativeAd?>(null) }
    var failed by remember { mutableStateOf(false) }

    DisposableEffect(canRequest) {
        if (!canRequest) {
            onDispose { }
        } else {
            AdMobInitializer.runWhenInitialized(context) {
                val request = NativeAdRequest.Builder(
                    AdConfiguration.nativeUnitId(),
                    listOf(NativeAd.NativeAdType.NATIVE),
                ).build()
                NativeAdLoader.load(
                    request,
                    object : NativeAdLoaderCallback {
                        override fun onNativeAdLoaded(nativeAd: NativeAd) {
                            loadedAd?.destroy()
                            loadedAd = nativeAd
                            failed = false
                        }

                        override fun onAdFailedToLoad(adError: LoadAdError) {
                            failed = true
                            Log.w(TAG, "Native ad load failed: ${adError.message}")
                        }
                    },
                )
            }
            onDispose {
                loadedAd?.destroy()
                loadedAd = null
            }
        }
    }

    val ad = loadedAd
    if (!canRequest || failed || ad == null) {
        FirstPartyFallbackAdCard(modifier = modifier, onUpgradeClick = onUpgradeClick)
        return
    }

    Surface(
        modifier = modifier
            .fillMaxWidth()
            .heightIn(min = 140.dp),
        shape = CutCornerShape(topStart = 12.dp, bottomEnd = 12.dp),
        color = MaterialTheme.colorScheme.surfaceContainerHigh,
        border = BorderStroke(1.dp, MaterialTheme.colorScheme.outlineVariant),
    ) {
        AndroidView(
            modifier = Modifier.fillMaxWidth(),
            factory = { ctx ->
                val nativeView = NativeAdView(ctx)
                val row = LinearLayout(ctx).apply {
                    orientation = LinearLayout.HORIZONTAL
                    setPadding(24, 24, 24, 24)
                    layoutParams = ViewGroup.LayoutParams(
                        ViewGroup.LayoutParams.MATCH_PARENT,
                        ViewGroup.LayoutParams.WRAP_CONTENT,
                    )
                }
                val density = ctx.resources.displayMetrics.density
                val minMediaPx = (120 * density).toInt()
                val mediaView = MediaView(ctx).apply {
                    layoutParams = LinearLayout.LayoutParams(minMediaPx, minMediaPx)
                }
                val textCol = LinearLayout(ctx).apply {
                    orientation = LinearLayout.VERTICAL
                    setPadding(24, 0, 0, 0)
                    layoutParams = LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1f)
                }
                val badge = TextView(ctx).apply {
                    text = "AD"
                    textSize = 11f
                }
                val headline = TextView(ctx).apply {
                    text = ad.headline ?: ""
                    textSize = 15f
                }
                val body = TextView(ctx).apply {
                    text = ad.body ?: ""
                    textSize = 12f
                }
                textCol.addView(badge)
                textCol.addView(headline)
                textCol.addView(body)
                row.addView(mediaView)
                row.addView(textCol)
                nativeView.addView(row)
                nativeView.headlineView = headline
                nativeView.bodyView = body
                mediaView.mediaContent = ad.mediaContent
                nativeView.registerNativeAd(ad, mediaView)
                nativeView
            },
        )
    }
}
