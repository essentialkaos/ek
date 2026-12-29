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
	"runtime"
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
	oldGetEUID := getEUID
	oldCompletionPaths := completionPaths
	defer func() {
		getEUID = oldGetEUID
		completionPaths = oldCompletionPaths
	}()

	info := usage.NewInfo("test", "file")

	info.AddCommand("clean", "Clean command", "file")
	info.AddOption("a:alpha", "Alpha")

	opts := options.Map{"a:alpha": {Type: options.BOOL}}

	getEUID = func() int { return 1 }

	c.Assert(Generate(info, opts, "test"), Equals, ErrRootRequired)

	getEUID = func() int { return 0 }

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

	c.Assert(Generate(nil, opts, "test"), Equals, ErrNilInfo)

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

	completionPaths = map[string][]string{
		BASH: {filepath.Join(dir, "missing")},
		ZSH:  {filepath.Join(dir, "missing")},
		FISH: {fishDir},
	}

	c.Assert(Generate(info, opts, "test", "txt"), IsNil)

	_, err = os.Stat(filepath.Join(bashDir, "test"))
	c.Assert(os.IsNotExist(err), Equals, true)
	_, err = os.Stat(filepath.Join(zshDir, "_test"))
	c.Assert(os.IsNotExist(err), Equals, true)

	// Missing completion directories are ignored
	completionPaths = map[string][]string{
		FISH: {filepath.Join(dir, "missing")},
	}

	err = Generate(info, opts, "test")

	c.Assert(errors.Is(err, ErrNothingInstalled), Equals, true)

	// Write errors are reported
	completionPaths = map[string][]string{BASH: {bashDir}, ZSH: {zshDir}, FISH: {fishDir}}
	c.Assert(os.Mkdir(filepath.Join(fishDir, "error.fish"), 0755), IsNil)

	err = Generate(info, opts, "error")

	c.Assert(err, ErrorMatches, `can't write fish completion file: .*is a directory`)
}

func (s *CompletionSuite) TestWriteCompletionFileHandling(c *C) {
	if runtime.GOOS == "windows" {
		c.Skip("File mode and symlink checks are not supported on Windows")
	}

	oldGetEUID := getEUID
	oldCompletionPaths := completionPaths
	defer func() {
		getEUID = oldGetEUID
		completionPaths = oldCompletionPaths
	}()

	getEUID = func() int { return 0 }

	dir := c.MkDir()
	fishDir := filepath.Join(dir, "fish")

	c.Assert(os.MkdirAll(fishDir, 0755), IsNil)

	completionPaths = map[string][]string{FISH: {fishDir}}

	info := usage.NewInfo("")
	opts := options.Map{}

	// Existing permissions are normalized to 0644
	permPath := filepath.Join(fishDir, "perm.fish")
	c.Assert(os.WriteFile(permPath, []byte("old"), 0600), IsNil)
	c.Assert(Generate(info, opts, "perm"), IsNil)

	permStat, err := os.Lstat(permPath)
	c.Assert(err, IsNil)
	c.Assert(permStat.Mode().Perm(), Equals, os.FileMode(0644))

	// Symlink is replaced, not followed
	targetPath := filepath.Join(dir, "target")
	c.Assert(os.WriteFile(targetPath, []byte("target"), 0644), IsNil)

	linkPath := filepath.Join(fishDir, "link.fish")
	c.Assert(os.Symlink(targetPath, linkPath), IsNil)
	c.Assert(Generate(info, opts, "link"), IsNil)

	linkStat, err := os.Lstat(linkPath)
	c.Assert(err, IsNil)
	c.Assert(linkStat.Mode()&os.ModeSymlink, Equals, os.FileMode(0))

	targetData, err := os.ReadFile(targetPath)
	c.Assert(err, IsNil)
	c.Assert(string(targetData), Equals, "target")
}
