# Preserve readable stack traces
-keepattributes SourceFile,LineNumberTable
-renamesourcefileattribute SourceFile

# kotlinx.serialization (models + Nav3 keys)
-keepattributes *Annotation*, InnerClasses
-dontnote kotlinx.serialization.AnnotationsKt
-keepclassmembers class kotlinx.serialization.json.** {
    *** Companion;
}
-keepclasseswithmembers class kotlinx.serialization.json.** {
    kotlinx.serialization.KSerializer serializer(...);
}
-keep,includedescriptorclasses class com.dirzaaulia.yomiru.**$$serializer { *; }
-keepclassmembers class com.dirzaaulia.yomiru.** {
    *** Companion;
}
-keepclasseswithmembers class com.dirzaaulia.yomiru.** {
    kotlinx.serialization.KSerializer serializer(...);
}

# android-youtube-player WebView JS bridge
-keepclassmembers class com.pierfrancescosoffritti.androidyoutubeplayer.core.player.** {
    @android.webkit.JavascriptInterface <methods>;
}
