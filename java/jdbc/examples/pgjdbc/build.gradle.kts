// Copyright Amazon.com, Inc. or its affiliates. All Rights Reserved.
// SPDX-License-Identifier: Apache-2.0

import org.gradle.api.tasks.testing.logging.TestExceptionFormat

plugins {
    id("java")
    id("application")
}

application {
    mainClass = "software.amazon.dsql.examples.ExamplePreferred"
}

group = "software.amazon.dsql.examples"
version = "1.0-SNAPSHOT"

repositories {
    if (providers.environmentVariable("USE_MAVEN_LOCAL").isPresent) {
        mavenLocal()
    }
    mavenCentral()
}

dependencies {
    implementation("com.zaxxer:HikariCP:7.1.0")
    implementation("software.amazon.dsql:aurora-dsql-jdbc-connector:1.5.1")

    testImplementation(platform("org.junit:junit-bom:6.1.3"))
    testImplementation("org.junit.jupiter:junit-jupiter")
    testRuntimeOnly("org.junit.platform:junit-platform-launcher")
}

// Keep the connector version in the coordinate above, where Dependabot can bump it.
// CI sets CONNECTOR_VERSION to test the example against the local connector build.
providers.environmentVariable("CONNECTOR_VERSION").orNull?.let { connectorVersion ->
    configurations.all {
        resolutionStrategy.force("software.amazon.dsql:aurora-dsql-jdbc-connector:$connectorVersion")
    }
}

tasks.test {
    useJUnitPlatform()

    testLogging {
        events("passed", "skipped", "failed", "standardOut", "standardError")
        exceptionFormat = TestExceptionFormat.FULL
    }
}

tasks.withType<Test> {
    this.testLogging {
        this.showStandardStreams = true
    }
}

tasks.withType<JavaExec> {
    this.enableAssertions = true
}
