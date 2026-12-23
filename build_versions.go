package main

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
)

// Only use literal declarations. Multiple modules must agree on the
// value before we can contradict a project-wide guide.
func (r *repository) literalSetting(matches func(string) bool, pattern *regexp.Regexp) (file, value string, err error) {
	for name := range r.files {
		if !matches(name) {
			continue
		}
		data, err := r.read(name)
		if err != nil || data == nil {
			return "", "", err
		}
		for _, m := range pattern.FindAllSubmatch(data, -1) {
			if value != "" && value != string(m[1]) {
				return "", "", nil
			}
			if file == "" || name < file {
				file = name
			}
			value = string(m[1])
		}
	}
	return file, value, nil
}

var rubyBuildArg = regexp.MustCompile(`^docker(?: |-)compose build .*--build-arg RUBY_VERSION=` + minimumVersionPattern + `(?:\s|$)`)
var rubyRequirement = regexp.MustCompile(`(?m)^\s*\w+\.required_ruby_version\s*=\s*["']>=\s*` + minimumVersionPattern + `["']`)

func (c *checker) rubyBuild(line string) error {
	m := rubyBuildArg.FindStringSubmatch(strings.TrimSpace(line))
	if m == nil {
		return nil
	}
	file, minimum, err := c.repo.literalSetting(func(f string) bool { return path.Ext(f) == ".gemspec" && path.Dir(f) == "." }, rubyRequirement)
	if err == nil {
		c.compareMinimum("Ruby", m[1], file, minimum)
	}
	return err
}

const wrapperProperties = "gradle/wrapper/gradle-wrapper.properties"

var gradleClaim = regexp.MustCompile(`(?i)^(?:[-*] +)?(target sdk|kotlin|agp|gradle|jvm target):? +` + minimumVersionPattern + `(?:[ ,]|\.?$)`)
var gradleSettings = map[string]*regexp.Regexp{
	"gradle":     regexp.MustCompile(`(?m)^distributionUrl\s*=.*?/gradle-([\d.]+)-(?:all|bin)\.zip\s*$`),
	"agp":        regexp.MustCompile(`(?m)^\s*classpath\s*[( ]*["']com\.android\.tools\.build:gradle:([\d.]+)["']`),
	"target sdk": regexp.MustCompile(`(?mi)^\s*(?:\w+_)?targetSdk(?:Version)?\s*=\s*(\d+)\s*$`),
	"kotlin":     regexp.MustCompile(`(?m)^\s*(?:ext\.)?kotlin_version\s*=\s*["']([\d.]+)["']`),
	"jvm target": regexp.MustCompile(`(?m)^\s*jvmTarget\.set\(JvmTarget\.JVM_(\d+)\)`),
}

func (c *checker) gradleVersion(line string) error {
	if !c.repo.files[wrapperProperties] && !c.repo.files["build.gradle"] && !c.repo.files["build.gradle.kts"] {
		return nil
	}
	// Ignore Markdown emphasis around labels and values.
	line = strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(line), "**", ""), "`", "")
	for _, claim := range strings.Split(line, ", ") {
		m := gradleClaim.FindStringSubmatch(claim)
		if m == nil {
			continue
		}
		key := strings.ToLower(m[1])
		file, actual, err := c.repo.literalSetting(func(f string) bool {
			if key == "gradle" {
				return f == wrapperProperties
			}
			if !slices.Contains([]string{"build.gradle", "build.gradle.kts", "versions.gradle"}, path.Base(f)) {
				return false
			}
			// A nested Gradle build can legitimately have different SDK versions.
			return c.repo.nearest(f, "settings.gradle", "settings.gradle.kts") == c.repo.nearest(c.doc, "settings.gradle", "settings.gradle.kts")
		}, gradleSettings[key])
		if err != nil {
			return err
		}
		if actual != "" && actual != m[2] && strings.Count(actual, ".") == strings.Count(m[2], ".") {
			c.report("version-mismatch", fmt.Sprintf("documented %s is %s, %s sets %s", m[1], m[2], file, actual))
		}
	}
	return nil
}
