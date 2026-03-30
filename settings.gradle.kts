rootProject.name = "flight-management"

pluginManagement {
    repositories {
        google()
        mavenCentral()
        gradlePluginPortal()
    }
}

dependencyResolutionManagement {
    repositories {
        google()
        mavenCentral()
    }
}

include(":frontend")
project(":frontend").projectDir = file("frontend")

include(":frontend:composeApp")