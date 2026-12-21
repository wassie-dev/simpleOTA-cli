package main

import (
	"strings"
	"testing"
)

func TestCheckMarkdown(t *testing.T) {
	tests := []struct {
		name, doc, want string
		commands        int
	}{
		{"valid", "Run `simpleota deployment ramp <id> --percent 50 --json`.", "", 1},
		{"global flag before command", "```sh\nsimpleota --project my-fleet deployment ramp abc --percent=10\n```", "", 1},
		{"placeholder command", "`simpleota deployment <command> --help`", "", 1},
		{"pipe ends the command", "```\necho x | simpleota deployment ramp abc --percent 5 | jq --raw-output .id\n```", "", 1},
		{"lone flag", "Pass `--percent <n>` to widen it.", "", 0},
		{"unknown command", "`simpleota deployment rollback <id>`", "'simpleota deployment' has no command rollback", 1},
		{"unknown root command", "```bash\nsimpleota deploy x\n```", "'simpleota' has no command deploy", 1},
		{"unknown flag", "`simpleota deployment ramp <id> --pct 50`", "'simpleota deployment ramp' has no flag --pct", 1},
		{"flag on another command", "`simpleota deployment --percent 5`", "'simpleota deployment' has no flag --percent", 1},
		{"optional flags", "`simpleota deployment ramp <id> [--json] [--pct 5]`", "'simpleota deployment ramp' has no flag --pct", 1},
		{"flag missing its value", "`simpleota deployment ramp <id> --percent --json`", "'simpleota deployment ramp' flag --percent needs a value", 1},
		{"flag after a placeholder command", "`simpleota deployment <id> --pct 5`", "no command under 'simpleota deployment' has the flag --pct", 1},
		{"unknown lone flags", "Pass `--force` or `-x`, not `-v`.\n```\n--pct 5\n```", "no command has the flag --force\nno command has the flag -x\nno command has the flag --pct", 0},
		{"inline code after a fence", "```sh\nsimpleota deployment ramp a --percent 5\n```\nPass `--pct` to `simpleota deployment ramp`.", "no command has the flag --pct", 2},
		{"tilde fence with a continuation", "~~~sh\nsimpleota deployment ramp a \\\n  --version\n```\nsimpleota deploy x\n~~~", "'simpleota deployment ramp' has no flag --version\n'simpleota' has no command deploy", 2},
		{"shell around the command", "```sh\nID=$(simpleota deployment ramp a --pct 5)\necho \"$(simpleota deployment --help)\" -n\nsimpleota deployment --help # lists ramp\nsimpleota deployment --help > help.txt\n```", "'simpleota deployment ramp' has no flag --pct", 4},
		{"other ways to write the command", "```\n./simpleota deployment rollback\nsimpleota.exe deployment rollback\nsh -c \"simpleota deployment --help\" -x\n```\n<code>simpleota deployment ramp &lt;id&gt; --pct 5</code>", "'simpleota deployment' has no command rollback\n'simpleota deployment' has no command rollback\n'simpleota deployment ramp' has no flag --pct", 4},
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
