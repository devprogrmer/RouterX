plugins {
    id("com.android.application") version "8.10.1"
    id("org.jetbrains.kotlin.android") version "2.2.21"
    id("org.jetbrains.kotlin.plugin.compose") version "2.2.21"
}
android {
    namespace = "net.routerx.mobile"
    compileSdk = 35
    buildToolsVersion = "35.0.0"
    ndkVersion = "27.3.13750724"
    defaultConfig {
        applicationId = "net.routerx.mobile"
        minSdk = 29
        targetSdk = 35
        ndk {
            abiFilters += listOf("arm64-v8a", "x86_64")
        }
        versionCode = 2
        versionName = "0.0.1-rc.1"
        testInstrumentationRunner = "androidx.test.runner.AndroidJUnitRunner"
    }
    val accountHost = providers.environmentVariable("RX_EMBEDDED_ACCOUNT_HOST").orElse("").get()
    require(accountHost.isEmpty() || (accountHost.length in 4..253 &&
        '.' in accountHost && accountHost.last() in 'a'..'z' &&
        accountHost.split('.').all { label ->
            label.length in 1..63 && label.first() != '-' && label.last() != '-' &&
                label.all { it in 'a'..'z' || it in '0'..'9' || it == '-' }
        })) { "Invalid build-time account hostname" }
    defaultConfig.manifestPlaceholders["checkoutHost"] = accountHost.ifEmpty { "checkout.invalid" }
    defaultConfig.buildConfigField("String", "ACCOUNT_HOST", "\"$accountHost\"")
    buildFeatures { compose = true; buildConfig = true }
    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
}
kotlin { jvmToolchain(17) }
dependencies {
    implementation(platform("androidx.compose:compose-bom:2025.05.01"))
    implementation("androidx.activity:activity-compose:1.10.1")
    implementation("androidx.compose.material3:material3")
    implementation("androidx.compose.ui:ui")
    testImplementation("junit:junit:4.13.2")
    androidTestImplementation(platform("androidx.compose:compose-bom:2025.05.01"))
    androidTestImplementation("androidx.compose.ui:ui-test-junit4")
    androidTestImplementation("androidx.test.ext:junit:1.2.1")
    androidTestImplementation("androidx.test:runner:1.6.2")
    debugImplementation("androidx.compose.ui:ui-test-manifest")
}
