package com.dirzaaulia.yomiru.di

import com.dirzaaulia.yomiru.ads.AdMobManager
import com.dirzaaulia.yomiru.repository.NetworkRepository
import com.dirzaaulia.yomiru.repository.NetworkRepositoryImpl
import com.dirzaaulia.yomiru.repository.WatchRepository
import com.dirzaaulia.yomiru.repository.WatchRepositoryImpl
import org.koin.android.ext.koin.androidContext
import org.koin.core.qualifier.named
import org.koin.dsl.module

val repositoryModule = module {
    single<NetworkRepository> {
        NetworkRepositoryImpl(
            client = get(named(KtorClientQualifiers.ANILIST_HTTP_CLIENT))
        )
    }
    single<WatchRepository> {
        WatchRepositoryImpl(
            context = androidContext(),
            httpClient = get(named(KtorClientQualifiers.YOMIRU_HTTP_CLIENT))
        )
    }
    single { AdMobManager(androidContext()) }
}
