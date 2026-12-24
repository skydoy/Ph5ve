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

    // O core Go (ph5ve) e embutido como libph5ve.so por ABI.
    // build/build.sh (alvos android-*) coloca os ficheiros em src/main/jniLibs.
    packaging {
        jniLibs {
            useLegacyPackaging = true
        }
    }
}

dependencies {
    // Sem dependencias externas: so Android SDK + AndroidX basico do template.
}
