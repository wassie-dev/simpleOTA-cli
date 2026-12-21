package main

import (
	"strings"
	"testing"
)

// The help pages below follow the CLI's layout, trimmed.
const rootHelp = `simpleota signs, uploads and rolls out ESP32 firmware with SimpleOTA.

Get started:
  simpleota login                                paste a dashboard token

Usage:
  simpleota <command>

In the current project:
  deployment  Create, list, show and change deployments

Flags:
      --json[=true|false]      print JSON instead of text
      --project slug           project to act on, by slug or ID
  -v, --version[=true|false]   print the version

Run 'simpleota <command> --help' for details.
`

const deploymentHelp = `A deployment offers one build to devices in the current project.

Usage:
  simpleota deployment <command>

Commands:
  ramp        Offer the build to a larger share of devices

Global flags:
      --json[=true|false]   print JSON instead of text
      --project slug        project to act on, by slug or ID

Examples:
  simpleota deployment ramp 5f0c2b1e-... --percent 50
`

const rampHelp = `Raise the share of targeted devices that are offered the build.

Results:
  offered   a list in a description, not a command

Usage:
  simpleota deployment ramp <deployment-id> --percent <n> [flags]

Flags:
      --percent n   raise the rollout to n percent
                    (required)

Global flags:
      --json[=true|false]   print JSON instead of text
      --project slug        project to act on, by slug or ID
`

func testTree() tree {
	return tree{
		"":                parseHelp(rootHelp),
		"deployment":      parseHelp(deploymentHelp),
		"deployment ramp": parseHelp(rampHelp),
	}
}

func TestParseHelp(t *testing.T) {
	root := parseHelp(rootHelp)
	if len(root.subs) != 1 || !root.subs["deployment"] {
		t.Errorf("root commands = %v, want only deployment", root.subs)
	}
	ramp := parseHelp(rampHelp)
	if len(ramp.subs) != 0 {
		t.Errorf("ramp commands = %v, want none", ramp.subs)
	}
	for name, want := range map[string]bool{"--percent": true, "--project": true, "--json": false, "--help": false} {
		if got, ok := ramp.flags[name]; !ok || got != want {
			t.Errorf("ramp flag %s: takes value %v, listed %v; want value %v", name, got, ok, want)
		}
	}
	if _, ok := root.flags["-v"]; !ok {
		t.Error("root short flag -v not found")
	}
	// The longest name is padded with a single space.
	build := parseHelp("Usage:\n  simpleota build <command>\n\nCommands:\n  list        List builds\n  make-strict Make a build strict-ready\n")
	if !build.subs["list"] || !build.subs["make-strict"] {
		t.Errorf("build commands = %v, want list and make-strict", build.subs)
	}
}

func TestCheckMarkdown(t *testing.T) {
	tests := []struct {
		name, doc, want string
		commands        int
	}{
		{"valid", "Run `simpleota deployment ramp <id> --percent 50 --json`.", "", 1},
		{"global flag before command", "```sh\nsimpleota --project my-fleet deployment ramp abc --percent=10\n```", "", 1},
		{"optional flag", "`simpleota deployment ramp <id> [--json]`", "", 1},
		{"placeholder command", "`simpleota deployment <command> --help`", "", 1},
		{"pipe ends the command", "```\necho x | simpleota deployment ramp abc --percent 5 | jq --raw-output .id\n```", "", 1},
		{"lone flag", "Pass `--percent <n>` to widen it.", "", 0},
		{"unknown command", "`simpleota deployment rollback <id>`", "'simpleota deployment' has no command rollback", 1},
		{"unknown root command", "```bash\nsimpleota deploy x\n```", "'simpleota' has no command deploy", 1},
		{"unknown flag", "`simpleota deployment ramp <id> --pct 50`", "'simpleota deployment ramp' has no flag --pct", 1},
		{"flag on another command", "`simpleota deployment --percent 5`", "'simpleota deployment' has no flag --percent", 1},
		{"unknown lone flag", "Pass `--force`.", "no command has the flag --force", 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			problems, n := checkMarkdown(testTree(), tc.doc)
			var got []string
			for _, p := range problems {
				got = append(got, p.msg)
			}
			if strings.Join(got, "\n") != tc.want {
				t.Errorf("problems = %q, want %q", got, tc.want)
			}
			if n != tc.commands {
				t.Errorf("checked %d commands, want %d", n, tc.commands)
			}
		})
	}
}

func TestCheckMarkdownIgnoresProse(t *testing.T) {
	doc := "Install the simpleota CLI. Call `simpleota_init()` from `simpleota.h`, and add `wassie-dev/simpleota`."
	if problems, n := checkMarkdown(testTree(), doc); len(problems) != 0 || n != 0 {
		t.Errorf("got %d commands and problems %v, want none", n, problems)
	}
}
