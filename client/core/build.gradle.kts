import org.jetbrains.kotlin.gradle.dsl.JvmTarget

plugins {
    id("org.jetbrains.kotlin.jvm")
}

val gdxVersion: String by project
val protobufVersion: String by project
val okhttpVersion: String by project
val orgJsonVersion: String by project

kotlin {
    jvmToolchain(21)
    compilerOptions {
        jvmTarget.set(JvmTarget.JVM_17)
    }
}

java {
    sourceCompatibility = JavaVersion.VERSION_17
    targetCompatibility = JavaVersion.VERSION_17
}

dependencies {
    api("com.badlogicgames.gdx:gdx:$gdxVersion")
    api("com.badlogicgames.gdx:gdx-freetype:$gdxVersion")
    api("com.google.protobuf:protobuf-java:$protobufVersion")
    api("com.squareup.okhttp3:okhttp:$okhttpVersion")
    api("org.json:json:$orgJsonVersion")

    testImplementation("junit:junit:4.13.2")
}
