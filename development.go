package main

import (
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var devcontainerPath = regexp.MustCompile(`^\.devcontainer(?:\.json|/(?:[^/]+/)?devcontainer\.json)$`)
var configurationCount = regexp.MustCompile(`(?i)\bthere are (two|three|[1-9]\d?) configurations\b`)
var dotnetIDE = regexp.MustCompile(`(?i)\bIDE (?:that supports|supporting) \.NET (\d{1,2})(?:\.0)? development\b`)
var dotnetFramework = regexp.MustCompile(`<TargetFramework>(net\d+\.0)</TargetFramework>`)
var namedProfile = regexp.MustCompile("(?i)\\blaunch profile [^`.]*?(?:called|named) `([^`]+)`")

func (c *checker) developmentSettings(line, section string) error {
	if (c.repo.files[".devcontainer.json"] || c.repo.dirs[".devcontainer"]) && strings.Contains(strings.ToLower(section), "codespaces") {
		if m := configurationCount.FindStringSubmatch(line); m != nil {
			expected, _ := strconv.Atoi(m[1])
			switch strings.ToLower(m[1]) {
			case "two":
				expected = 2
			case "three":
				expected = 3
			}
			count := 0
			for f := range c.repo.files {
				if devcontainerPath.MatchString(f) {
					count++
				}
			}
			if count > 0 && expected != count {
				c.report("config-count", fmt.Sprintf("documented %d Codespaces configurations, found %d devcontainer.json files", expected, count))
			}
		}
	}

	if !c.repo.files["global.json"] && !strings.Contains(line, "profile") {
		return nil
	}
	if m := dotnetIDE.FindStringSubmatch(line); m != nil && c.repo.files["global.json"] {
		return c.dotnetVersion(m[1])
	}
	if m := namedProfile.FindStringSubmatch(line); m != nil {
		return c.launchProfile(m[1])
	}
	return nil
}

func (c *checker) dotnetVersion(claim string) error {
	data, err := c.repo.read("global.json")
	if err != nil {
		return err
	}
	var global struct{ SDK struct{ Version string } }
	if json.Unmarshal(data, &global) != nil {
		return nil
	}
	file, framework, err := c.repo.literalSetting(func(f string) bool { return path.Ext(f) == ".csproj" }, dotnetFramework)
	if err != nil {
		return err
	}
	major, _, _ := strings.Cut(global.SDK.Version, ".")
	if framework == "net"+major+".0" && slices.Compare(versionParts(claim), versionParts(major)) < 0 {
		c.report("version-mismatch", fmt.Sprintf("documented .NET %s, %s targets %s and global.json selects SDK %s", claim, file, framework, global.SDK.Version))
	}
	return nil
}

func (c *checker) launchProfile(name string) error {
	file := ""
	for f := range c.repo.files {
		if strings.HasSuffix("/"+f, "/Properties/launchSettings.json") {
			if file != "" {
				return nil
			}
			file = f
		}
	}
	if file == "" {
		return nil
	}
	data, err := c.repo.read(file)
	if err != nil {
		return err
	}
	var settings struct{ Profiles map[string]json.RawMessage }
	if json.Unmarshal(data, &settings) == nil && len(settings.Profiles) > 0 && settings.Profiles[name] == nil {
		c.report("dead-profile", name+" is not a launch profile in "+file)
	}
	return nil
}
