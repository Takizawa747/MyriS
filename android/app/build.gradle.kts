plugins {
    alias(libs.plugins.android.application)
    alias(libs.plugins.kotlin.compose)
    alias(libs.plugins.cyclonedx)
}

// Release signing is read from the environment only. Nothing secret is stored in the repository.
// Without these variables the release build is produced unsigned.
val releaseSigningEnv = listOf(
    "MYRIS_SIGNING_STORE_FILE",
    "MYRIS_SIGNING_STORE_PASSWORD",
    "MYRIS_SIGNING_KEY_ALIAS",
    "MYRIS_SIGNING_KEY_PASSWORD",
).associateWith { providers.environmentVariable(it).orNull }
val hasReleaseSigning = releaseSigningEnv.values.all { !it.isNullOrBlank() }

android {
    namespace = "com.myricbot.myris"
    compileSdk {
        version = release(37) {
            minorApiLevel = 2
        }
    }

    defaultConfig {
        applicationId = "com.myricbot.myris"
        minSdk = 28
        targetSdk = 37
        versionCode = 1
        versionName = "0.1.0-dev"

        testInstrumentationRunner = "androidx.test.runner.AndroidJUnitRunner"
    }

    signingConfigs {
        if (hasReleaseSigning) {
            create("release") {
                storeFile = file(releaseSigningEnv.getValue("MYRIS_SIGNING_STORE_FILE")!!)
                storePassword = releaseSigningEnv.getValue("MYRIS_SIGNING_STORE_PASSWORD")
                keyAlias = releaseSigningEnv.getValue("MYRIS_SIGNING_KEY_ALIAS")
                keyPassword = releaseSigningEnv.getValue("MYRIS_SIGNING_KEY_PASSWORD")
                enableV2Signing = true
                enableV3Signing = true
            }
        }
    }

    buildTypes {
        debug {
            applicationIdSuffix = ".debug"
            versionNameSuffix = "-debug"
            isPseudoLocalesEnabled = true
        }
        release {
            isMinifyEnabled = true
            isShrinkResources = true
            proguardFiles(
                getDefaultProguardFile("proguard-android-optimize.txt"),
                "proguard-rules.pro",
            )
            signingConfig = signingConfigs.findByName("release")
        }
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    buildFeatures {
        compose = true
        buildConfig = true
    }

    androidResources {
        generateLocaleConfig = true
        localeFilters += listOf("en", "az", "tr", "ru")
    }

    // Do not embed the dependency metadata block in the APK signing block.
    dependenciesInfo {
        includeInApk = false
        includeInBundle = false
    }

    packaging {
        resources {
            excludes += "/META-INF/{AL2.0,LGPL2.1}"
        }
    }

    lint {
        abortOnError = true
        checkReleaseBuilds = true
        checkDependencies = false
        error += listOf(
            "HardcodedText",
            "MissingTranslation",
            "ExtraTranslation",
            "SetTextI18n",
            "RtlHardcoded",
            "Typos",
        )
        disable += listOf(
            "GradleDependency",
            "AndroidGradlePluginVersion",
            "NewerVersionAvailable",
        )
    }

    testOptions {
        unitTests.isReturnDefaultValues = false
    }
}

dependencies {
    implementation(libs.androidx.core.ktx)
    implementation(libs.androidx.appcompat)
    implementation(libs.androidx.activity.compose)
    implementation(libs.androidx.lifecycle.runtime.compose)
    implementation(libs.androidx.datastore.preferences)

    implementation(platform(libs.androidx.compose.bom))
    implementation(libs.androidx.compose.ui)
    implementation(libs.androidx.compose.foundation)
    implementation(libs.androidx.compose.material3)
    implementation(libs.androidx.compose.ui.tooling.preview)
    debugImplementation(libs.androidx.compose.ui.tooling)

    testImplementation(libs.junit)

    androidTestImplementation(platform(libs.androidx.compose.bom))
    androidTestImplementation(libs.androidx.compose.ui.test.junit4)
    androidTestImplementation(libs.androidx.test.ext.junit)
    androidTestImplementation(libs.androidx.test.runner)
    debugImplementation(libs.androidx.compose.ui.test.manifest)
}

// Software bill of materials for the release build: what ships in the APK and under which license.
tasks.named<org.cyclonedx.gradle.CyclonedxDirectTask>("cyclonedxDirectBom") {
    includeConfigs = listOf("releaseRuntimeClasspath")
    componentName = "myris-android"
    projectType = org.cyclonedx.model.Component.Type.APPLICATION
    includeLicenseText = false
    jsonOutput = layout.buildDirectory.file("reports/sbom/myris-android.cdx.json")
    xmlOutput = layout.buildDirectory.file("reports/sbom/myris-android.cdx.xml")
}
