package main

import (
	"fmt"
	"html"
	"regexp"
	"strings"
)

// problem is a reference the CLI does not have.
type problem struct {
	line int
	msg  string
}

var (
	inlineCode = regexp.MustCompile("`([^`]+)`")
	codeTag    = regexp.MustCompile(`<code>(.*?)</code>`)
	// loneFlag matches "--percent", "--percent=5" and "-v".
	loneFlag = regexp.MustCompile(`^(--[a-z][a-z0-9-]*|-[A-Za-z])(=|$)`)
)

// checkMarkdown checks every simpleota command in the document's code, and
// every flag that starts a piece of code, against the tree. It returns the
// problems and how many commands it checked.
func checkMarkdown(t tree, doc string) (problems []problem, commands int) {
	fence := ""
	lines := strings.Split(doc, "\n")
	for i := 0; i < len(lines); i++ {
		n, line := i+1, lines[i]
		if marker := fenceMarker(line); marker != "" && (fence == "" || marker == fence) {
			if fence == "" {
				fence = marker
			} else {
				fence = ""
			}
			continue
		}
		var snippets []string
		if fence != "" {
			for strings.HasSuffix(line, `\`) && i+1 < len(lines) {
				i++
				line = strings.TrimSuffix(line, `\`) + " " + lines[i]
			}
			snippets = []string{line}
		} else {
			for _, m := range inlineCode.FindAllStringSubmatch(line, -1) {
				snippets = append(snippets, m[1])
			}
			for _, m := range codeTag.FindAllStringSubmatch(line, -1) {
				snippets = append(snippets, html.UnescapeString(m[1]))
			}
		}
		for _, s := range snippets {
			fields := strings.Fields(s)
			if len(fields) > 0 {
				if m := loneFlag.FindStringSubmatch(fields[0]); m != nil && !t.hasFlag("", m[1]) {
					problems = append(problems, problem{n, fmt.Sprintf("no command has the flag %s", m[1])})
				}
			}
			for _, args := range invocations(fields) {
				commands++
				if msg := checkArgs(t, args); msg != "" {
					problems = append(problems, problem{n, msg})
				}
			}
		}
	}
	return problems, commands
}

// fenceMarker returns "```" or "~~~" if the line opens or closes a fenced
// code block, or "".
func fenceMarker(line string) string {
	line = strings.TrimSpace(line)
	for _, m := range []string{"```", "~~~"} {
		if strings.HasPrefix(line, m) {
			return m
		}
	}
	return ""
}

// invocations returns the arguments of each simpleota command in a line of
// shell, up to the end of that command.
func invocations(fields []string) [][]string {
	var out [][]string
	for i, f := range fields {
		name, quote := program(f)
		if name != "simpleota" {
			continue
		}
		var args []string
		for _, a := range fields[i+1:] {
			if a == "|" || a == "||" || a == "&&" || a == ";" || a == "<" ||
				strings.HasPrefix(a, ">") || strings.HasPrefix(a, "2>") || strings.HasPrefix(a, "#") {
				break
			}
			trimmed := strings.TrimRight(a, `);"'`)
			args = append(args, strings.TrimLeft(trimmed, `"'`))
			if strings.ContainsAny(a[len(trimmed):], ");"+quote) {
				break
			}
		}
		out = append(out, args)
	}
	return out
}

// program returns the program a shell word runs, without a command
// substitution, an opening quote, "./" or ".exe" around it, and the quote
// it opened, if any.
func program(word string) (name, quote string) {
	if i := strings.LastIndex(word, "$("); i >= 0 {
		word = word[i+2:]
	}
	if strings.HasPrefix(word, `"`) || strings.HasPrefix(word, "'") {
		quote, word = word[:1], word[1:]
	}
	word = strings.TrimPrefix(strings.TrimPrefix(word, "./"), `.\`)
	return strings.TrimSuffix(word, ".exe"), quote
}

// checkArgs follows the arguments down the command tree, checking each
// subcommand and each flag of the command it reaches, and returns the first
// problem, or "". Square brackets for optional parts are ignored. After a
// <placeholder> where a subcommand belongs, a flag only has to exist on
// some command under the path reached.
func checkArgs(t tree, args []string) string {
	key, path, cmd := "", "simpleota", t[""]
	anySub := false
	wantValue := ""
	for _, a := range args {
		a = strings.Trim(a, "[]")
		isFlag := strings.HasPrefix(a, "-") && a != "-"
		switch {
		case a == "":
		case wantValue != "" && isFlag:
			return fmt.Sprintf("'%s' flag %s needs a value", path, wantValue)
		case wantValue != "":
			wantValue = ""
		case isFlag && anySub:
			name, _, _ := strings.Cut(a, "=")
			if !t.hasFlag(key, name) {
				return fmt.Sprintf("no command under '%s' has the flag %s", path, name)
			}
		case isFlag:
			name, _, hasValue := strings.Cut(a, "=")
			takesValue, ok := cmd.flags[name]
			if !ok {
				return fmt.Sprintf("'%s' has no flag %s", path, name)
			}
			if takesValue && !hasValue {
				wantValue = name
			}
		case anySub, len(cmd.subs) == 0:
			// An argument of a command without subcommands.
		case strings.HasPrefix(a, "<"):
			anySub = true
		case cmd.subs[a]:
			key = strings.TrimSpace(key + " " + a)
			path += " " + a
			cmd = t[key]
		default:
			return fmt.Sprintf("'%s' has no command %s", path, a)
		}
	}
	return ""
}
