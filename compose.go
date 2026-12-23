package main

import (
	"bytes"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"
)

var composeCommand = regexp.MustCompile(`^docker(?: |-)compose (build|up|restart|start|stop)(?: (?:--no-deps|--build|--detach|-d|--pull=always|--no-cache))*(?: ([\w][\w.-]*))?\s*(?:#.*)?$`)
var composePath = regexp.MustCompile(`^(?:docker-)?compose(?:\.(?:override|example))?\.ya?ml$`)

// Use an example manifest only if the guide actually references it.
// Multiple files or overrides require knowing how they are combined.
func (r *repository) composeFile(doc []byte) string {
	file := ""
	for f := range r.files {
		if !composePath.MatchString(f) {
			continue
		}
		if strings.Contains(f, ".override.") {
			return ""
		}
		if strings.Contains(f, ".example.") && !bytes.Contains(doc, []byte(f)) {
			continue
		}
		if file != "" {
			return ""
		}
		file = f
	}
	return file
}

func (c *checker) compose(line string) error {
	if c.composeManifest == "" || !strings.Contains(line, "compose") {
		return nil
	}
	m := composeCommand.FindStringSubmatch(strings.TrimSpace(line))
	if m == nil {
		return nil
	}
	file := c.composeManifest
	data, err := c.repo.read(file)
	if err != nil {
		return err
	}
	var config struct {
		Include  any
		Services map[string]struct {
			Image   string
			Build   any
			Extends any
		}
	}
	if yaml.Unmarshal(data, &config) != nil || len(config.Services) == 0 || config.Include != nil {
		return nil
	}
	canBuild := false
	for name, service := range config.Services {
		if strings.Contains(name, "$") || service.Extends != nil {
			return nil
		}
		if service.Build != nil || service.Image == "" {
			canBuild = true
		}
	}
	if _, ok := config.Services[m[2]]; m[2] != "" && !ok {
		c.report("dead-service", m[2]+" is not a service in "+file)
	} else if m[1] == "build" && !canBuild {
		c.report("compose-build", file+" only declares images, no services have a build context")
	}
	return nil
}
