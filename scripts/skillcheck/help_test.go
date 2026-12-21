package main

import (
	"strings"
	"testing"
	"time"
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
	// Examples and other lines after the commands are not commands.
	deployment := parseHelp(deploymentHelp)
	if len(deployment.subs) != 1 || !deployment.subs["ramp"] {
		t.Errorf("deployment commands = %v, want only ramp", deployment.subs)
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

// The CLI prints the parent's help for an unknown command, so a line read as
// a command by mistake must stop the walk, not repeat it forever.
func TestLoadTree(t *testing.T) {
	pages := map[string]string{"": rootHelp, "deployment": deploymentHelp, "deployment ramp": rampHelp}
	cli := func(path []string) (string, error) {
		for p := strings.Join(path, " "); ; p = p[:max(strings.LastIndex(p, " "), 0)] {
			if page, ok := pages[p]; ok {
				return page, nil
			}
		}
	}
	got, err := loadTree(cli)
	if err != nil || len(got) != len(pages) {
		t.Fatalf("loadTree = %d commands, %v; want %d, nil", len(got), err, len(pages))
	}

	pages[""] = rootHelp + "\nNotes:\n  tokens   are never printed\n"
	done := make(chan error, 1)
	go func() {
		_, err := loadTree(cli)
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), "simpleota tokens") {
			t.Errorf("loadTree error = %v, want one about 'simpleota tokens'", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("loadTree did not stop")
	}
}
