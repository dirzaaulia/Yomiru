package com.dirzaaulia.yomiru.repository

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
    suspend fun getCatalog(filter: WatchFilter, limit: Int = 36, offset: Int = 0): Result<List<WatchCatalogItem>>
    suspend fun getEpisodes(anilistId: Int): Result<List<WatchEpisodeItem>>
}

class WatchRepositoryImpl(
    private val httpClient: HttpClient,
) : WatchRepository {
    private val apiBase = BuildConfig.YOMIRU_API_URL.trimEnd('/')

    private fun countryCode(): String =
        Locale.getDefault().country.uppercase().ifBlank { "ID" }

    override suspend fun getCatalog(
        filter: WatchFilter,
        limit: Int,
        offset: Int,
    ): Result<List<WatchCatalogItem>> = withContext(Dispatchers.IO) {
        runCatching {
            httpClient.get("$apiBase/v1/catalog") {
                parameter("country", countryCode())
                parameter("filter", filter.apiValue)
                parameter("limit", limit)
                parameter("offset", offset)
            }.body<List<WatchCatalogItem>>()
        }
    }

    override suspend fun getEpisodes(anilistId: Int): Result<List<WatchEpisodeItem>> =
        withContext(Dispatchers.IO) {
            runCatching {
                httpClient.get("$apiBase/v1/episodes/$anilistId") {
                    parameter("country", countryCode())
                }.body<List<WatchEpisodeItem>>()
            }
        }
}
