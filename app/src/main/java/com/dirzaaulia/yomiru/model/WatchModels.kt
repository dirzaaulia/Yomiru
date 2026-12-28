package com.dirzaaulia.yomiru.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

enum class WatchFilter(val apiValue: String, val label: String) {
    ALL("all", "All"),
    NEW("new", "New"),
    EXPIRING_SOON("expiring_soon", "Leaving Soon"),
    FREE_FOREVER("free_forever", "Free Forever"),
    MOVIES("movies", "Movies"),
}

@Serializable
data class WatchCatalogItem(
    @SerialName("anilist_id") val anilistId: Int,
    @SerialName("title_romaji") val titleRomaji: String = "",
    @SerialName("title_english") val titleEnglish: String? = null,
    @SerialName("format") val format: String = "TV",
    @SerialName("cover_image_url") val coverImageUrl: String? = null,
    @SerialName("banner_image_url") val bannerImageUrl: String? = null,
    @SerialName("season_year") val seasonYear: Int? = null,
    @SerialName("available_episodes") val availableEpisodes: Int = 0,
    @SerialName("latest_published_at") val latestPublishedAt: String? = null,
    @SerialName("earliest_expires_at") val earliestExpiresAt: String? = null,
    @SerialName("has_embeddable") val hasEmbeddable: Boolean = true,
) {
    val displayTitle: String
        get() = titleEnglish?.takeIf { it.isNotBlank() } ?: titleRomaji
}

@Serializable
data class WatchEpisodeItem(
    @SerialName("video_id") val videoId: String,
    @SerialName("channel_id") val channelId: String = "",
    @SerialName("channel_name") val channelName: String = "",
    @SerialName("episode_number") val episodeNumber: Int? = null,
    @SerialName("is_movie") val isMovie: Boolean = false,
    @SerialName("title") val title: String = "",
    @SerialName("thumbnail_url") val thumbnailUrl: String? = null,
    @SerialName("duration_seconds") val durationSeconds: Int = 0,
    @SerialName("published_at") val publishedAt: String? = null,
    @SerialName("audio_lang") val audioLang: String = "ja",
    @SerialName("sub_langs") val subLangs: List<String> = emptyList(),
    @SerialName("is_dub") val isDub: Boolean = false,
    @SerialName("is_embeddable") val isEmbeddable: Boolean = true,
    @SerialName("availability_status") val availabilityStatus: String = "AVAILABLE",
    @SerialName("expires_at") val expiresAt: String? = null,
)
