package main

import (
	"path/filepath"
	"testing"
)

func TestManifestVersions(t *testing.T) {
	dir := fixture(t, map[string]string{
		"README.md":     "Requires PHP >= 8.1 with extensions.\nInstall Git, Node.js >= 18 with npm.\nNode >= 20 || >= 22\nNode >= 22.0.0\n\n```sh\ndocker-compose build --build-arg RUBY_VERSION=3.0 app\n```\n",
		"composer.json": `{"require":{"php":">=8.3"}}`,
		"package.json":  `{"engines":{"node":"^22.0.0 || ^20.1.0 || >=24.0.0"}}`,
		"app.gemspec":   `spec.required_ruby_version = ">= 3.1.2"`,
	})
	expectIssues(t, dir, "README.md:1 version-mismatch", "README.md:2 version-mismatch", "README.md:7 version-mismatch")
}

func TestGradleVersions(t *testing.T) {
	dir := fixture(t, map[string]string{
		"AGENTS.md": "- **Target SDK:** 34 (Compile SDK: 34).\n- Kotlin 2.0.1 and Java 17.\n- AGP 8.1.1\n- Gradle 8.4.1\n- JVM target: `11`\n- Gradle 9.0.1\n",
		"gradle/wrapper/gradle-wrapper.properties": "distributionUrl=https\\://services.gradle.org/distributions/gradle-9.0.1-bin.zip",
		"build.gradle":               "ext.kotlin_version = '2.1.0'\nclasspath 'com.android.tools.build:gradle:8.2.0'\n",
		"nested/settings.gradle.kts": "", "nested/build.gradle.kts": "targetSdk = 34",
		"versions.gradle":      "app_targetSdk = 35\n",
		"app/build.gradle.kts": "jvmTarget.set(JvmTarget.JVM_17)",
	})
	expectIssues(t, dir, "AGENTS.md:1 version-mismatch", "AGENTS.md:2 version-mismatch", "AGENTS.md:3 version-mismatch", "AGENTS.md:4 version-mismatch", "AGENTS.md:5 version-mismatch")
	writeFile(t, filepath.Join(dir, "build.gradle.kts"), "jvmTarget.set(JvmTarget.JVM_11)")
	expectIssues(t, dir, "AGENTS.md:1 version-mismatch", "AGENTS.md:2 version-mismatch", "AGENTS.md:3 version-mismatch", "AGENTS.md:4 version-mismatch")
}

func TestDevelopmentSettings(t *testing.T) {
	dir := fixture(t, map[string]string{
		"README.md":                          "Any IDE supporting .NET 7 development will work.\n\n## Codespaces\n\nThere are two configurations to choose from.\n\n## Running\n\nThere are two configurations.\n\nUse the launch profile called `Api (test)`.\nUse the launch profile called `Api`.\n",
		"global.json":                        `{"sdk":{"version":"9.0.0"}}`,
		"Api/Api.csproj":                     "<Project><PropertyGroup><TargetFramework>net9.0</TargetFramework></PropertyGroup></Project>",
		".devcontainer/devcontainer.json":    "{}",
		"Api/Properties/launchSettings.json": `{"profiles":{"Api":{}}}`,
	})
	expectIssues(t, dir, "README.md:1 version-mismatch", "README.md:5 config-count", "README.md:11 dead-profile")
}
