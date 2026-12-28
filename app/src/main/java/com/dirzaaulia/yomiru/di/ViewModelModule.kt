package com.dirzaaulia.yomiru.di

import com.dirzaaulia.yomiru.screen.detail.DetailViewModel
import com.dirzaaulia.yomiru.screen.developer.DeveloperViewModel
import com.dirzaaulia.yomiru.screen.home.HomeViewModel
import com.dirzaaulia.yomiru.screen.list.ListViewModel
import com.dirzaaulia.yomiru.screen.onboarding.OnboardingViewModel
import com.dirzaaulia.yomiru.screen.search.SearchViewModel
import com.dirzaaulia.yomiru.screen.watch.WatchViewModel
import org.koin.core.module.dsl.viewModelOf
import org.koin.dsl.module

val viewModelModule = module {
    viewModelOf(::HomeViewModel)
    viewModelOf(::WatchViewModel)
    viewModelOf(::SearchViewModel)
    viewModelOf(::DetailViewModel)
    viewModelOf(::ListViewModel)
    viewModelOf(::OnboardingViewModel)
    viewModelOf(::DeveloperViewModel)
}
