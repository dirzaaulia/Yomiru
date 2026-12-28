package com.dirzaaulia.yomiru.ads

import android.app.Activity
import android.content.Context
import android.util.Log
import com.google.android.ump.ConsentInformation
import com.google.android.ump.ConsentRequestParameters
import com.google.android.ump.UserMessagingPlatform
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import java.util.concurrent.CopyOnWriteArraySet
import java.util.concurrent.atomic.AtomicBoolean

private const val TAG = "Yomiru_UMP"

object ConsentController {
    private val _canRequestAds = MutableStateFlow(false)
    val canRequestAds: StateFlow<Boolean> = _canRequestAds.asStateFlow()

    private val _isPrivacyOptionsRequired = MutableStateFlow(false)
    val isPrivacyOptionsRequired: StateFlow<Boolean> = _isPrivacyOptionsRequired.asStateFlow()

    private val isGathering = AtomicBoolean(false)
    private val grantedListeners = CopyOnWriteArraySet<() -> Unit>()
    private val revokedListeners = CopyOnWriteArraySet<() -> Unit>()

    fun registerOnGrantedListener(listener: () -> Unit) {
        grantedListeners.add(listener)
    }

    fun registerOnRevokedListener(listener: () -> Unit) {
        revokedListeners.add(listener)
    }

    fun syncFromCache(context: Context): Boolean {
        val allowed = runCatching {
            val info = UserMessagingPlatform.getConsentInformation(context)
            _isPrivacyOptionsRequired.value =
                info.privacyOptionsRequirementStatus == ConsentInformation.PrivacyOptionsRequirementStatus.REQUIRED
            info.canRequestAds()
        }.getOrDefault(false)
        updateCanRequestAds(allowed)
        return allowed
    }

    fun gatherConsent(activity: Activity, onComplete: (Boolean) -> Unit = {}) {
        if (!isGathering.compareAndSet(false, true)) {
            onComplete(syncFromCache(activity))
            return
        }
        val params = ConsentRequestParameters.Builder()
            .setTagForUnderAgeOfConsent(false)
            .build()
        val consentInfo = runCatching {
            UserMessagingPlatform.getConsentInformation(activity)
        }.getOrElse { err ->
            Log.w(TAG, "ConsentInformation unavailable: ${err.message}")
            isGathering.set(false)
            updateCanRequestAds(false)
            onComplete(false)
            return
        }
        refreshStates(consentInfo)

        consentInfo.requestConsentInfoUpdate(
            activity,
            params,
            {
                UserMessagingPlatform.loadAndShowConsentFormIfRequired(activity) { formError ->
                    if (formError != null) {
                        Log.w(TAG, "Consent form notice (${formError.errorCode}): ${formError.message}")
                    }
                    isGathering.set(false)
                    val allowed = refreshStates(consentInfo)
                    if (allowed) {
                        AdMobInitializer.initialize(activity)
                    }
                    onComplete(allowed)
                }
            },
            { requestError ->
                Log.w(TAG, "Consent info update failed (${requestError.errorCode}): ${requestError.message}")
                isGathering.set(false)
                val allowed = refreshStates(consentInfo)
                if (allowed) {
                    AdMobInitializer.initialize(activity)
                }
                onComplete(allowed)
            },
        )
    }

    fun showPrivacyOptionsForm(activity: Activity, onDismissed: () -> Unit = {}) {
        UserMessagingPlatform.showPrivacyOptionsForm(activity) { formError ->
            if (formError != null) {
                Log.w(TAG, "Privacy options error (${formError.errorCode}): ${formError.message}")
            }
            val info = runCatching { UserMessagingPlatform.getConsentInformation(activity) }.getOrNull()
            if (info != null) {
                val allowed = refreshStates(info)
                if (allowed) AdMobInitializer.initialize(activity)
            }
            onDismissed()
        }
    }

    private fun refreshStates(info: ConsentInformation): Boolean {
        _isPrivacyOptionsRequired.value =
            info.privacyOptionsRequirementStatus == ConsentInformation.PrivacyOptionsRequirementStatus.REQUIRED
        val allowed = info.canRequestAds()
        updateCanRequestAds(allowed)
        return allowed
    }

    private fun updateCanRequestAds(allowed: Boolean) {
        val prev = _canRequestAds.value
        _canRequestAds.value = allowed
        if (allowed && !prev) {
            grantedListeners.forEach { it() }
        } else if (!allowed && prev) {
            revokedListeners.forEach { it() }
        }
    }
}
