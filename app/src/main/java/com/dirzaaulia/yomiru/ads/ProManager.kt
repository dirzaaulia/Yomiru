package com.dirzaaulia.yomiru.ads

import android.content.Context
import android.util.Log
import com.dirzaaulia.yomiru.BuildConfig
import com.revenuecat.purchases.Purchases
import com.revenuecat.purchases.PurchasesConfiguration
import com.revenuecat.purchases.getCustomerInfoWith
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow

private const val TAG = "Yomiru_Pro"

/**
 * Safe RevenueCat wrapper for optional "Yomiru Pro" lifetime ad-free entitlement.
 * Skips configuration gracefully when REVENUECAT_API_KEY is blank.
 */
object ProManager {
    private val _isPro = MutableStateFlow(false)
    val isPro: StateFlow<Boolean> = _isPro.asStateFlow()

    fun configure(context: Context) {
        val key = BuildConfig.REVENUECAT_API_KEY
        if (key.isBlank()) {
            Log.d(TAG, "RevenueCat API key blank; running in free ad-supported mode")
            return
        }
        runCatching {
            Purchases.configure(PurchasesConfiguration.Builder(context, key).build())
            Purchases.sharedInstance.getCustomerInfoWith(
                onError = { Log.w(TAG, "RevenueCat check failed: ${it.message}") },
                onSuccess = { info ->
                    _isPro.value = info.entitlements["pro"]?.isActive == true
                },
            )
        }.onFailure { err ->
            Log.w(TAG, "RevenueCat configure skipped: ${err.message}")
        }
    }
}
