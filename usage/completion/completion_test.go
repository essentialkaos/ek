package completion

// ////////////////////////////////////////////////////////////////////////////////// //
//                                                                                    //
//                         Copyright (c) 2026 ESSENTIAL KAOS                          //
//      Apache License, Version 2.0 <https://www.apache.org/licenses/LICENSE-2.0>     //
//                                                                                    //
// ////////////////////////////////////////////////////////////////////////////////// //

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/essentialkaos/ek/v14/options"
	"github.com/essentialkaos/ek/v14/usage"
	"github.com/essentialkaos/ek/v14/usage/completion/bash"
	"github.com/essentialkaos/ek/v14/usage/completion/fish"
	"github.com/essentialkaos/ek/v14/usage/completion/zsh"

	. "github.com/essentialkaos/check"
)

// ////////////////////////////////////////////////////////////////////////////////// //

func Test(t *testing.T) { TestingT(t) }

type CompletionSuite struct{}

// ////////////////////////////////////////////////////////////////////////////////// //

var _ = Suite(&CompletionSuite{})

// ////////////////////////////////////////////////////////////////////////////////// //

func (s *CompletionSuite) TestGenerate(c *C) {
	oldLookPath := lookPath
	oldGeteuid := geteuid
	oldCompletionPaths := completionPaths
	defer func() {
		lookPath = oldLookPath
		geteuid = oldGeteuid
		completionPaths = oldCompletionPaths
	}()

	info := usage.NewInfo("test", "file")

	info.AddCommand("clean", "Clean command", "file")
	info.AddOption("a:alpha", "Alpha")

	opts := options.Map{"a:alpha": {Type: options.BOOL}}

	geteuid = func() int { return 1 }
	lookPath = func(shell string) (string, error) {
		return "", errors.New("not found")
	}

	c.Assert(Generate(info, opts, "test"), Equals, ErrRootRequired)

	geteuid = func() int { return 0 }

	dir := c.MkDir()
	bashDir := filepath.Join(dir, "bash")
	zshDir := filepath.Join(dir, "zsh")
	fishDir := filepath.Join(dir, "fish")

	c.Assert(os.MkdirAll(bashDir, 0755), IsNil)
	c.Assert(os.MkdirAll(zshDir, 0755), IsNil)
	c.Assert(os.MkdirAll(fishDir, 0755), IsNil)

	completionPaths = map[string][]string{
		BASH: {filepath.Join(dir, "missing"), bashDir},
		ZSH:  {zshDir},
		FISH: {fishDir},
	}

	lookPath = func(shell string) (string, error) {
		switch shell {
		case BASH, ZSH, FISH:
			return "/usr/bin/" + shell, nil
		}

		return "", errors.New("not found")
	}

	for _, name := range []string{"", ".", "..", "../escape", "a/b", `a\b`, "a\x00b"} {
		err := Generate(info, opts, name)

		c.Assert(errors.Is(err, ErrInvalidName), Equals, true, Commentf("name %q", name))
	}

	_, err := os.Stat(filepath.Join(dir, "escape"))
	c.Assert(os.IsNotExist(err), Equals, true)

	c.Assert(Generate(info, opts, "test", "txt"), IsNil)

	bashData, err := os.ReadFile(filepath.Join(bashDir, "test"))
	c.Assert(err, IsNil)
	c.Assert(string(bashData), Equals, bash.GenerateWithOptions(info, opts, "test", "txt"))

	zshData, err := os.ReadFile(filepath.Join(zshDir, "_test"))
	c.Assert(err, IsNil)
	c.Assert(string(zshData), Equals, zsh.Generate(info, opts, "test", "txt"))

	fishData, err := os.ReadFile(filepath.Join(fishDir, "test.fish"))
	c.Assert(err, IsNil)
	c.Assert(string(fishData), Equals, fish.GenerateWithOptions(info, opts, "test", "txt"))

	c.Assert(os.Remove(filepath.Join(bashDir, "test")), IsNil)
	c.Assert(os.Remove(filepath.Join(zshDir, "_test")), IsNil)

	lookPath = func(shell string) (string, error) {
		if shell == FISH {
			return "/usr/bin/fish", nil
		}

		return "", errors.New("not found")
	}

	c.Assert(Generate(info, opts, "test", "txt"), IsNil)

	_, err = os.Stat(filepath.Join(bashDir, "test"))
	c.Assert(os.IsNotExist(err), Equals, true)
	_, err = os.Stat(filepath.Join(zshDir, "_test"))
	c.Assert(os.IsNotExist(err), Equals, true)

	lookPath = func(string) (string, error) {
		return "", errors.New("not found")
	}

	err = Generate(info, opts, "test")

	c.Assert(errors.Is(err, ErrNothingInstalled), Equals, true)

	// Missing completion directories are reported
	completionPaths = map[string][]string{
		FISH: {filepath.Join(dir, "missing")},
	}

	lookPath = func(shell string) (string, error) {
		return "/usr/bin/" + shell, nil
	}

	err = Generate(info, opts, "test")

	c.Assert(err, NotNil)
	c.Assert(err, ErrorMatches, `(?s).*can't find .* completion directory.*`)

	// Write errors are reported
	completionPaths = map[string][]string{BASH: {bashDir}, ZSH: {zshDir}, FISH: {fishDir}}
	c.Assert(os.Mkdir(filepath.Join(fishDir, "error.fish"), 0755), IsNil)

	err = Generate(info, opts, "error")

	c.Assert(err, ErrorMatches, `can't write fish completion file: .*is a directory`)
}
