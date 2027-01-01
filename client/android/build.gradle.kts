plugins {
    alias(libs.plugins.android.application)
}

val natives: Configuration by configurations.creating

val generatedJniLibsDir = layout.buildDirectory.dir("generated/jniLibs")

android {
    namespace = "com.pokemno.client.android"
    compileSdk = 35
    buildToolsVersion = "36.0.0"

    defaultConfig {
        applicationId = "com.pokemno.client"
        minSdk = 24
        targetSdk = 35
        versionCode = 1
        versionName = "0.1.0"
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    sourceSets {
        getByName("main") {
            jniLibs.directories.add(generatedJniLibsDir.get().asFile.path)
            assets.directories.add("../core-gdx/src/main/resources")
        }
    }

    packaging {
        resources {
            excludes += setOf(
                "META-INF/AL2.0",
                "META-INF/LGPL2.1",
            )
        }
    }
}

dependencies {
    implementation(project(":core-gdx"))
    implementation(libs.gdx.backend.android)
    implementation(libs.gdx.controllers.android)
    implementation(libs.kotlinx.coroutines.android)
    implementation(libs.androidx.core.ktx)

    natives(libs.gdx.platform) {
        artifact { classifier = "natives-arm64-v8a" }
    }
    natives(libs.gdx.platform) {
        artifact { classifier = "natives-armeabi-v7a" }
    }
    natives(libs.gdx.platform) {
        artifact { classifier = "natives-x86_64" }
    }
    natives(libs.gdx.freetype.platform) {
        artifact { classifier = "natives-arm64-v8a" }
    }
    natives(libs.gdx.freetype.platform) {
        artifact { classifier = "natives-armeabi-v7a" }
    }
    natives(libs.gdx.freetype.platform) {
        artifact { classifier = "natives-x86_64" }
    }
}

val extractAndroidNatives by tasks.registering {
    inputs.files(natives)
    outputs.dir(generatedJniLibsDir)

    doLast {
        val outputRoot = generatedJniLibsDir.get().asFile
        outputRoot.deleteRecursively()
        val abiMap = mapOf(
            "natives-arm64-v8a.jar" to "arm64-v8a",
            "natives-armeabi-v7a.jar" to "armeabi-v7a",
            "natives-x86_64.jar" to "x86_64",
        )
        natives.files.forEach { jarFile ->
            val abi = abiMap.entries.firstOrNull { (suffix, _) -> jarFile.name.endsWith(suffix) }?.value
                ?: return@forEach
            val abiDir = outputRoot.resolve(abi)
            abiDir.mkdirs()
            copy {
                from(zipTree(jarFile))
                into(abiDir)
                include("*.so")
            }
        }
    }
}

tasks.named("preBuild").configure {
    dependsOn(extractAndroidNatives)
}
