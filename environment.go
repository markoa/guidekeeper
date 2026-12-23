package main

import (
	"bytes"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
)

const envKey = `[A-Z][A-Z0-9]*(?:_[A-Z0-9]+){2,}`

var documentedKey = regexp.MustCompile("^(?:[-*] )?`(" + envKey + ")`:|\\b(" + envKey + ") must be\\b")
var envAccess = regexp.MustCompile(`\b(?:process\.env\.|(?:process\.env\[|os\.environ\[|(?:os\.getenv|os\.environ\.get|read_config_bool)\()\s*["'])(` + envKey + `)\b`)

// A missing name alone is weak evidence. Require either an expanded
// abbreviation or one inserted qualifier after a common product prefix.
func expandedKey(short, long string) bool {
	if short == long || len(long) <= len(short) {
		return false
	}
	if strings.HasSuffix(short, "_PASS") && long == short+"WORD" {
		return true
	}
	a, b := strings.Split(short, "_"), strings.Split(long, "_")
	if len(b) != len(a)+1 || a[0] != b[0] {
		return false
	}
	for i := 1; i < len(a); i++ {
		if a[i] != b[i] {
			return slices.Equal(a[i:], b[i+1:])
		}
	}
	return false
}

func (c *checker) checkEnvironment(line string) error {
	if !strings.Contains(line, "_") {
		return nil
	}
	m := documentedKey.FindStringSubmatch(strings.TrimSpace(line))
	if m == nil {
		return nil
	}
	key := m[1] + m[2]
	if c.environment == nil {
		if err := c.readEnvironment(); err != nil {
			return err
		}
	}
	if c.environment[key] != "" {
		return nil
	}
	var replacement string
	for candidate := range c.environment {
		if expandedKey(key, candidate) {
			if replacement != "" {
				return nil
			}
			replacement = candidate
		}
	}
	if replacement != "" {
		c.report("dead-env", fmt.Sprintf("documented %s, %s reads %s instead", key, c.environment[replacement], replacement))
	}
	return nil
}

// Index source literals only on demand. Never inspect the process
// environment or load local dotenv files.
func (c *checker) readEnvironment() error {
	c.environment = map[string]string{}
	for file := range c.repo.files {
		switch path.Ext(file) {
		case ".js", ".jsx", ".ts", ".tsx", ".py":
		default:
			continue
		}
		if strings.Contains("/"+file, "/node_modules/") || strings.Contains("/"+file, "/vendor/") {
			continue
		}
		data, err := c.repo.read(file)
		if err != nil {
			return err
		}
		if !bytes.Contains(data, []byte("env")) && !bytes.Contains(data, []byte("read_config_bool")) {
			continue
		}
		for line := range bytes.SplitSeq(data, []byte("\n")) {
			line = bytes.TrimSpace(line)
			if bytes.HasPrefix(line, []byte("//")) || bytes.HasPrefix(line, []byte("#")) {
				continue
			}
			for _, m := range envAccess.FindAllSubmatch(line, -1) {
				key := string(m[1])
				if old := c.environment[key]; old == "" || file < old {
					c.environment[key] = file
				}
			}
		}
	}
	return nil
}
