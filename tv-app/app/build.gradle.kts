plugins { id("com.android.application"); id("org.jetbrains.kotlin.android") }

android {
    namespace = "com.turbocyber.tclremotecare"
    compileSdk = 36
    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
    kotlinOptions {
        jvmTarget = "17"
    }
    buildFeatures {
        buildConfig = true
    }
    defaultConfig {
        applicationId = "com.turbocyber.tclremotecare"
        minSdk = 23
        targetSdk = 35
        versionCode = 2
        versionName = "0.2.0"
    }
}

dependencies {
    implementation("com.squareup.okhttp3:okhttp:4.12.0")
    implementation("androidx.security:security-crypto:1.1.0-alpha06")
    implementation("io.github.webrtc-sdk:android:150.7871.10")
}
