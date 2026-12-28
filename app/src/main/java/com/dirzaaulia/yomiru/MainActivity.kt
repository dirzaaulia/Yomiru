package com.dirzaaulia.yomiru

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.material3.adaptive.ExperimentalMaterial3AdaptiveApi
import androidx.compose.material3.adaptive.currentWindowAdaptiveInfo
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.core.splashscreen.SplashScreen.Companion.installSplashScreen
import com.dirzaaulia.yomiru.ads.AdMobManager
import com.dirzaaulia.yomiru.ads.ConsentController
import com.dirzaaulia.yomiru.navigation.YomiruNavigation
import com.dirzaaulia.yomiru.ui.splash.SumiESplash
import com.dirzaaulia.yomiru.ui.theme.YomiruTheme
import org.koin.android.ext.android.inject

class MainActivity : ComponentActivity() {

    private val adMobManager: AdMobManager by inject()

    @OptIn(ExperimentalMaterial3AdaptiveApi::class)
    override fun onCreate(savedInstanceState: Bundle?) {
        installSplashScreen()
        super.onCreate(savedInstanceState)

        ConsentController.gatherConsent(this) { allowed ->
            if (allowed) {
                adMobManager.warmUpAdsIfConsented()
            }
        }

        enableEdgeToEdge()
        setContent {
            YomiruTheme {
                // Only on a cold start: a configuration change must not replay the writing.
                var writing by remember { mutableStateOf(savedInstanceState == null) }
                Box(modifier = Modifier.fillMaxSize()) {
                    YomiruNavigation()
                    if (writing) {
                        SumiESplash(
                            windowSizeClass = currentWindowAdaptiveInfo().windowSizeClass,
                            onFinished = { writing = false },
                        )
                    }
                }
            }
        }
    }

    override fun onResume() {
        super.onResume()
        adMobManager.appOpenAdManager.showIfAvailable(this)
    }
}
