plugins {
    alias(libs.plugins.android.application)
}

val natives by configurations.creating

android {
    namespace = "com.pokemno.client.android"
    compileSdk = 35

    defaultConfig {
        applicationId = "com.pokemno.client"
        minSdk = 24
        targetSdk = 35
        versionCode = 1
        versionName = "0.1.0"
    }

    sourceSets {
        getByName("main") {
            assets.directories.add(rootProject.file("assets").absolutePath)
            jniLibs.directories.add(file("libs").absolutePath)
        }
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
}

dependencies {
    implementation(project(":core"))
    implementation(libs.gdx.backend.android)
    natives(variantOf(libs.gdx.platform) { classifier("natives-armeabi-v7a") })
    natives(variantOf(libs.gdx.platform) { classifier("natives-arm64-v8a") })
    natives(variantOf(libs.gdx.platform) { classifier("natives-x86_64") })
    natives(variantOf(libs.gdx.freetype.platform) { classifier("natives-armeabi-v7a") })
    natives(variantOf(libs.gdx.freetype.platform) { classifier("natives-arm64-v8a") })
    natives(variantOf(libs.gdx.freetype.platform) { classifier("natives-x86_64") })
}

tasks.register("copyAndroidNatives") {
    doFirst {
        listOf("armeabi-v7a", "arm64-v8a", "x86_64").forEach { abi ->
            file("libs/$abi").mkdirs()
        }
    }
    doLast {
        natives.files.forEach { jar ->
            val abi = when {
                jar.name.contains("armeabi-v7a") -> "armeabi-v7a"
                jar.name.contains("arm64-v8a") -> "arm64-v8a"
                jar.name.contains("x86_64") -> "x86_64"
                else -> return@forEach
            }
            copy {
                from(zipTree(jar))
                include("*.so")
                into("libs/$abi")
            }
        }
    }
}

tasks.matching { it.name.contains("merge") && it.name.contains("JniLibFolders") }.configureEach {
    dependsOn("copyAndroidNatives")
}
