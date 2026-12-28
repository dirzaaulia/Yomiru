package com.dirzaaulia.yomiru.repository

import android.content.Context
import android.telephony.TelephonyManager
import com.dirzaaulia.yomiru.BuildConfig
import com.dirzaaulia.yomiru.model.WatchCatalogItem
import com.dirzaaulia.yomiru.model.WatchEpisodeItem
import com.dirzaaulia.yomiru.model.WatchFilter
import io.ktor.client.HttpClient
import io.ktor.client.call.body
import io.ktor.client.request.get
import io.ktor.client.request.parameter
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import java.util.Locale

interface WatchRepository {
    fun detectedCountryCode(): String
    suspend fun getCatalog(
        filter: WatchFilter,
        countryCode: String? = null,
        limit: Int = 36,
        offset: Int = 0,
    ): Result<List<WatchCatalogItem>>

    suspend fun getEpisodes(
        anilistId: Int,
        countryCode: String? = null,
    ): Result<List<WatchEpisodeItem>>
}

class WatchRepositoryImpl(
    private val context: Context,
    private val httpClient: HttpClient,
) : WatchRepository {
    private val apiBase = BuildConfig.YOMIRU_API_URL.trimEnd('/')

    /**
     * Resolves the viewer's real ISO-3166-1 alpha-2 country code without runtime permissions:
     * 1) Cellular network country (e.g. "ID" even when phone language is en-US)
     * 2) SIM card issuer country
     * 3) Device locale fallback ("ID" if blank)
     */
    override fun detectedCountryCode(): String {
        val tm = runCatching {
            context.getSystemService(Context.TELEPHONY_SERVICE) as? TelephonyManager
        }.getOrNull()
        val networkIso = tm?.networkCountryIso?.trim()?.uppercase().orEmpty()
        if (networkIso.length == 2) return networkIso
        val simIso = tm?.simCountryIso?.trim()?.uppercase().orEmpty()
        if (simIso.length == 2) return simIso
        val localeIso = Locale.getDefault().country.trim().uppercase()
        return if (localeIso.length == 2) localeIso else "ID"
    }

    override suspend fun getCatalog(
        filter: WatchFilter,
        countryCode: String?,
        limit: Int,
        offset: Int,
    ): Result<List<WatchCatalogItem>> = withContext(Dispatchers.IO) {
        val cc = countryCode?.trim()?.uppercase()?.takeIf { it.isNotBlank() } ?: detectedCountryCode()
        runCatching {
            httpClient.get("$apiBase/v1/catalog") {
                if (cc != "ALL") parameter("country", cc) else parameter("country", "")
                parameter("filter", filter.apiValue)
                parameter("limit", limit)
                parameter("offset", offset)
            }.body<List<WatchCatalogItem>>()
        }
    }

    override suspend fun getEpisodes(
        anilistId: Int,
        countryCode: String?,
    ): Result<List<WatchEpisodeItem>> = withContext(Dispatchers.IO) {
        val cc = countryCode?.trim()?.uppercase()?.takeIf { it.isNotBlank() } ?: detectedCountryCode()
        runCatching {
            httpClient.get("$apiBase/v1/episodes/$anilistId") {
                if (cc != "ALL") parameter("country", cc) else parameter("country", "")
            }.body<List<WatchEpisodeItem>>()
        }
    }
}
