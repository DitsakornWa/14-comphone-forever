plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
}

val comphoneVersion = file("../../../core/version/VERSION")
    .readLines()
    .map { it.trim() }
    .filter { it.isNotEmpty() }

android {
    namespace = "com.comphone.app"
    compileSdk = 35

    defaultConfig {
        applicationId = "com.comphone.app"
        minSdk = 26
        targetSdk = 35
        versionName = comphoneVersion[0]
        versionCode = comphoneVersion[1].toInt()
    }

    signingConfigs {
        create("comphone") {
            storeFile = file("../signing/comphone.keystore")
            storePassword = "comphone"
            keyAlias = "comphone"
            keyPassword = "comphone"
        }
    }

    buildTypes {
        release {
            isMinifyEnabled = false
            signingConfig = signingConfigs.getByName("comphone")
        }
        debug {
            signingConfig = signingConfigs.getByName("comphone")
        }
    }
    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
    kotlinOptions {
        jvmTarget = "17"
    }
    buildFeatures {
        viewBinding = true
    }
    packaging {
        jniLibs {
            useLegacyPackaging = true
            keepDebugSymbols += setOf("**/libcloudflared.so")
        }
    }
}

dependencies {
    implementation("androidx.core:core-ktx:1.15.0")
    implementation("androidx.appcompat:appcompat:1.7.0")
    implementation("com.google.android.material:material:1.12.0")
    implementation("androidx.activity:activity-ktx:1.9.3")
    implementation("androidx.lifecycle:lifecycle-runtime-ktx:2.8.7")
    implementation("com.squareup.okhttp3:okhttp:4.12.0")
    implementation("com.google.zxing:core:3.5.3")
    implementation("org.nanohttpd:nanohttpd:2.3.1")
    implementation("org.jetbrains.kotlinx:kotlinx-coroutines-android:1.9.0")
    testImplementation("junit:junit:4.13.2")
}
