plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
}

android {
    namespace = "dev.ph5ve.app"
    compileSdk = 34

    defaultConfig {
        applicationId = "dev.ph5ve.app"
        minSdk = 24
        targetSdk = 34
        versionCode = 1
        versionName = "0.1.0"
    }

    buildTypes {
        release {
            isMinifyEnabled = false
        }
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
    kotlinOptions {
        jvmTarget = "17"
    }

    // The Go core (ph5ve) is embedded as libph5ve.so per ABI.
    // build/build.sh (android-* targets) puts the files in src/main/jniLibs.
    packaging {
        jniLibs {
            useLegacyPackaging = true
        }
    }
}

dependencies {
    // No external dependencies: only the Android SDK + the basic AndroidX of the template.
}
