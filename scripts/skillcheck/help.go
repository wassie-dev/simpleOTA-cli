package main

import (
	"fmt"
	"os/exec"
	"regexp"
	"strings"
)

// command is what one help page says a command accepts.
type command struct {
	flags map[string]bool // "--percent" or "-v" -> whether it takes a value
	subs  map[string]bool
}

// tree maps a command path, such as "deployment ramp" ("" for the root), to
// its command.
type tree map[string]*command

// hasFlag reports whether any command in the tree has the flag.
func (t tree) hasFlag(name string) bool {
	for _, c := range t {
		if _, ok := c.flags[name]; ok {
			return true
		}
	}
	return false
}

// loadTree reads the help of every command of the CLI at bin.
func loadTree(bin string) (tree, error) {
	t := tree{}
	var walk func(path []string) error
	walk = func(path []string) error {
		args := append(append([]string{}, path...), "--help")
		out, err := exec.Command(bin, args...).Output() // #nosec G204 G702 -- runs the CLI under test, given by the caller
		if err != nil {
			return fmt.Errorf("%s %s: %w", bin, strings.Join(args, " "), err)
		}
		c := parseHelp(string(out))
		t[strings.Join(path, " ")] = c
		for sub := range c.subs {
			if err := walk(append(append([]string{}, path...), sub)); err != nil {
				return err
			}
		}
		return nil
	}
	return t, walk(nil)
}

var (
	// flagLine matches "  -v, --version[=true|false]   ..." and
	// "      --percent n   ...".
	flagLine = regexp.MustCompile(`^\s+(?:(-[A-Za-z]), )?(--[A-Za-z0-9-]+)(\[=[^\]]*\])?( \S+)?`)
	// commandLine matches "  ramp        Offer the build ...".
	commandLine = regexp.MustCompile(`^  ([a-z][a-z0-9-]*) +\S`)
)

// parseHelp reads the commands and flags a help page lists after its usage
// line. Sections before it are descriptions, whose lists are not commands.
func parseHelp(text string) *command {
	// The help flag is hidden from every page but works on all of them.
	c := &command{flags: map[string]bool{"--help": false, "-h": false}, subs: map[string]bool{}}
	section := ""
	afterUsage := false
	for _, line := range strings.Split(text, "\n") {
		if line != "" && line[0] != ' ' {
			section = ""
			if strings.HasSuffix(line, ":") {
				section = strings.TrimSuffix(line, ":")
				afterUsage = afterUsage || section == "Usage"
			}
			continue
		}
		switch {
		case !afterUsage, section == "Usage", section == "Examples", section == "":
		case section == "Flags", section == "Global flags":
			if m := flagLine.FindStringSubmatch(line); m != nil {
				takesValue := m[3] == "" && m[4] != ""
				c.flags[m[2]] = takesValue
				if m[1] != "" {
					c.flags[m[1]] = takesValue
				}
			}
		default:
			if m := commandLine.FindStringSubmatch(line); m != nil {
				c.subs[m[1]] = true
			}
		}
	}
	return c
}
