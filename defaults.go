package main

import (
	"fmt"
	"path"
	"regexp"
	"strconv"
	"strings"
)

type fallback struct {
	value, file string
	numeric     bool
}

var optionKey = regexp.MustCompile("^`([A-Z][A-Z0-9_]+)`$")
var optionItem = regexp.MustCompile("^`([A-Z][A-Z0-9_]+)` +[-–] ")
var defaultValue = regexp.MustCompile("(?i)\\bdefault +(?:is|=) +(?:`([^`]+)`|(-?[0-9]+(?:\\.[0-9]+)?))[.]?\\s*$")
var pythonSetting = regexp.MustCompile(`^\s*([A-Z][A-Z0-9_]+)\s*=\s*(?:(int|float)\(\s*)?os\.(?:getenv|environ\.get)\(\s*["']([A-Z][A-Z0-9_]+)["']\s*,\s*(.+)$`)
var pythonLiteral = regexp.MustCompile(`^(?:"([^"\\]*)"|'([^'\\]*)'|(-?[0-9]+(?:\.[0-9]+)?))\s*\)(\)?)\s*(?:#.*)?$`)

// Index simple assignments in Python settings modules on the first
// documented default. Conflicting or computed values stay unknown.
func (c *checker) readDefaults() error {
	c.defaults = map[string]fallback{}
	for file := range c.repo.files {
		if path.Ext(file) != ".py" || (path.Base(file) != "settings.py" && path.Base(file) != "config.py" && path.Base(path.Dir(file)) != "settings") {
			continue
		}
		data, err := c.repo.read(file)
		if err != nil {
			return err
		}
		for line := range strings.SplitSeq(string(data), "\n") {
			m := pythonSetting.FindStringSubmatch(line)
			if m == nil || m[1] != m[3] {
				continue
			}
			key := m[1]
			val := pythonLiteral.FindStringSubmatch(m[4])
			if val == nil || (m[2] != "") != (val[4] != "") {
				c.defaults[key] = fallback{}
				continue
			}
			f := fallback{val[1] + val[2] + val[3], file, val[3] != "" || m[2] != ""}
			if old, ok := c.defaults[key]; ok {
				if old.value != f.value || old.numeric != f.numeric {
					c.defaults[key] = fallback{}
					continue
				}
				if old.file < file {
					continue
				}
			}
			c.defaults[key] = f
		}
	}
	return nil
}

func (c *checker) checkDefault(b, prev block) error {
	if b.kind != proseBlock || !strings.Contains(strings.ToLower(b.text), "default") {
		return nil
	}
	for i, line := range strings.Split(b.text, "\n") {
		value := defaultValue.FindStringSubmatch(line)
		if value == nil {
			continue
		}
		key := optionItem.FindStringSubmatch(strings.TrimSpace(line))
		if key == nil && i == 0 && strings.HasPrefix(line, "Values:") && b.first-prev.first <= 3 && prev.kind == proseBlock {
			key = optionKey.FindStringSubmatch(strings.TrimSpace(prev.text))
		}
		if key == nil {
			continue
		}
		if c.defaults == nil {
			if err := c.readDefaults(); err != nil {
				return err
			}
		}
		f := c.defaults[key[1]]
		stated := value[1] + value[2]
		if f.file == "" || f.value == stated {
			continue
		}
		if f.numeric {
			a, e1 := strconv.ParseFloat(f.value, 64)
			b, e2 := strconv.ParseFloat(stated, 64)
			if e1 != nil || e2 != nil || a == b {
				continue
			}
		}
		c.line = b.first + i
		c.report("default-mismatch", fmt.Sprintf("%s defaults to %q in %s, documented as %q", key[1], f.value, f.file, stated))
	}
	return nil
}
