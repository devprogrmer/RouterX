plugins {
    id("com.android.application") version "8.10.1"
}
android {
    namespace = "net.routerx.probe"
    compileSdk = 35
    buildToolsVersion = "35.0.0"
    ndkVersion = "27.3.13750724"
    defaultConfig {
        applicationId = "net.routerx.probe"
        versionCode = 1
        minSdk = 29
        targetSdk = 35
    }
    flavorDimensions += "identity"
    productFlavors {
        create("allowed") { dimension = "identity" }
        create("excluded") { dimension = "identity"; applicationIdSuffix = ".other" }
    }
}
