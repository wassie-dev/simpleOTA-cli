// Command skillcheck fails when a markdown file under a directory refers to
// a simpleota command, subcommand or flag that the built CLI's help does not
// list.
//
// It reads inline code, <code> tags and fenced code blocks, joining lines
// that end in a backslash. It does not read indented code blocks, commands
// written in prose, a CLI run by a path other than ./, backtick command
// substitution, or flags after a redirection.
//
// Usage:
//
//	go run ./scripts/skillcheck <simpleota binary> <directory>
package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: skillcheck <simpleota binary> <directory>")
		os.Exit(2)
	}
	if err := run(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(bin, dir string) error {
	t, err := loadTree(cliHelp(bin))
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	files := root.FS()
	total, failed := 0, 0
	err = fs.WalkDir(files, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".md" {
			return err
		}
		doc, err := fs.ReadFile(files, path)
		if err != nil {
			return err
		}
		problems, n := checkMarkdown(t, string(doc))
		total += n
		for _, p := range problems {
			fmt.Fprintf(os.Stderr, "%s:%d: %s\n", filepath.Join(dir, path), p.line, p.msg)
		}
		failed += len(problems)
		return nil
	})
	switch {
	case err != nil:
		return err
	case total == 0:
		return fmt.Errorf("no simpleota commands found under %s", dir)
	case failed > 0:
		return fmt.Errorf("%d reference(s) the CLI does not have", failed)
	}
	fmt.Printf("%d simpleota commands under %s match the CLI's help\n", total, dir)
	return nil
}
