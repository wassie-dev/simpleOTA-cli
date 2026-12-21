package main

import (
	"fmt"
	"regexp"
	"strings"
)

// problem is a reference the CLI does not have.
type problem struct {
	line int
	msg  string
}

var inlineCode = regexp.MustCompile("`([^`]+)`")

// checkMarkdown checks every simpleota command in the document's code, and
// every flag written alone in inline code, against the tree. It returns the
// problems and how many commands it checked.
func checkMarkdown(t tree, doc string) (problems []problem, commands int) {
	inFence := false
	for i, line := range strings.Split(doc, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			inFence = !inFence
			continue
		}
		var snippets []string
		if inFence {
			snippets = []string{line}
		} else {
			for _, m := range inlineCode.FindAllStringSubmatch(line, -1) {
				snippets = append(snippets, m[1])
			}
		}
		for _, s := range snippets {
			fields := strings.Fields(s)
			if !inFence && len(fields) > 0 && strings.HasPrefix(fields[0], "--") {
				if name, _, _ := strings.Cut(fields[0], "="); !t.hasFlag(name) {
					problems = append(problems, problem{i + 1, fmt.Sprintf("no command has the flag %s", name)})
				}
			}
			for _, args := range invocations(fields) {
				commands++
				if msg := checkArgs(t, args); msg != "" {
					problems = append(problems, problem{i + 1, msg})
				}
			}
		}
	}
	return problems, commands
}

// invocations returns the arguments of each simpleota command in a line of
// shell, up to the end of that command.
func invocations(fields []string) [][]string {
	var out [][]string
	for i, f := range fields {
		if strings.TrimPrefix(f, "$(") != "simpleota" {
			continue
		}
		var args []string
		for _, a := range fields[i+1:] {
			if a == "|" || a == "||" || a == "&&" || a == ";" || a == "<" ||
				strings.HasPrefix(a, ">") || strings.HasPrefix(a, "2>") || strings.HasPrefix(a, "#") {
				break
			}
			trimmed := strings.TrimRight(a, ");")
			args = append(args, trimmed)
			if trimmed != a {
				break
			}
		}
		out = append(out, args)
	}
	return out
}

// checkArgs follows the arguments down the command tree, checking each
// subcommand and each flag of the command it reaches, and returns the first
// problem, or "". Square brackets for optional parts are ignored, and a
// <placeholder> where a subcommand belongs ends the check.
func checkArgs(t tree, args []string) string {
	path, cmd := "simpleota", t[""]
	wantValue := false
	for _, a := range args {
		a = strings.Trim(a, "[]")
		switch {
		case a == "":
		case wantValue:
			wantValue = false
		case strings.HasPrefix(a, "-"):
			name, _, hasValue := strings.Cut(a, "=")
			takesValue, ok := cmd.flags[name]
			if !ok {
				return fmt.Sprintf("'%s' has no flag %s", path, name)
			}
			wantValue = takesValue && !hasValue
		case len(cmd.subs) == 0:
			// An argument of a command without subcommands.
		case strings.HasPrefix(a, "<"):
			return ""
		case cmd.subs[a]:
			path += " " + a
			cmd = t[strings.TrimPrefix(path, "simpleota ")]
		default:
			return fmt.Sprintf("'%s' has no command %s", path, a)
		}
	}
	return ""
}
