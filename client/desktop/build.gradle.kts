plugins {
    alias(libs.plugins.kotlin.jvm)
    application
}

kotlin {
    jvmToolchain(21)
    compilerOptions {
        jvmTarget.set(org.jetbrains.kotlin.gradle.dsl.JvmTarget.JVM_17)
        allWarningsAsErrors.set(true)
    }
}

java {
    sourceCompatibility = JavaVersion.VERSION_17
    targetCompatibility = JavaVersion.VERSION_17
}

application {
    mainClass.set("com.pokemno.client.desktop.DesktopLauncherKt")
}

dependencies {
    implementation(project(":core-gdx"))
    implementation(libs.gdx.backend.lwjgl3)
    implementation(libs.gdx.controllers.desktop)
    runtimeOnly(libs.gdx.platform) {
        artifact { classifier = "natives-desktop" }
    }
    runtimeOnly(libs.gdx.freetype.platform) {
        artifact { classifier = "natives-desktop" }
    }
}
