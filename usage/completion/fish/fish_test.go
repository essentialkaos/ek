package fish

// ////////////////////////////////////////////////////////////////////////////////// //
//                                                                                    //
//                         Copyright (c) 2026 ESSENTIAL KAOS                          //
//      Apache License, Version 2.0 <https://www.apache.org/licenses/LICENSE-2.0>     //
//                                                                                    //
// ////////////////////////////////////////////////////////////////////////////////// //

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"

	"github.com/essentialkaos/ek/v14/usage"

	. "github.com/essentialkaos/check"
)

// ////////////////////////////////////////////////////////////////////////////////// //

const _RESULT1 = `# Completion for test
# This completion is automatically generated

function __fish_test_get_command
  set -l cmd (commandline -opc)

  if test (count $cmd) -gt 0
    set -e cmd[1]
  end

  set -l commands 'print' 'clean'
  set -l arg_opts 
  set -l skip_next
  set -l end_opts

  for token in $cmd
    if test -n "$skip_next"
      set -e skip_next
      continue
    end

    if test -z "$end_opts"
      if test "$token" = "--"
        set end_opts "true"
        continue
      end

      if string match -q -- '-*' "$token"
        if not string match -q -- '*=*' "$token"
          if contains -- "$token" $arg_opts
            set skip_next "true"
          end
        end
        continue
      end
    end

    if contains -- "$token" $commands
      printf '%s\n' "$token"
      return 0
    end

    return 1
  end

  return 1
end

function __fish_test_get_arg_count
  set -l cmd (commandline -opc)

  if test (count $cmd) -gt 0
    set -e cmd[1]
  end

  set -l commands 'print' 'clean'
  set -l arg_opts 
  set -l skip_next
  set -l end_opts
  set -l command_found
  set -l args

  if test (count $commands) -eq 0
    set command_found "true"
  end

  for token in $cmd
    if test -n "$skip_next"
      set -e skip_next
      continue
    end

    if test -z "$end_opts"
      if test "$token" = "--"
        set end_opts "true"
        continue
      end

      if string match -q -- '-*' "$token"
        if not string match -q -- '*=*' "$token"
          if contains -- "$token" $arg_opts
            set skip_next "true"
          end
        end
        continue
      end
    end

    if test -n "$command_found"
      set -a args "$token"
    else if contains -- "$token" $commands
      set command_found "true"
    end
  end

  printf '%s\n' (count $args)
end

function __fish_test_no_command
  set -l cmd (__fish_test_get_command)
  test -z "$cmd"
end

function __fish_test_using_command
  set -l cmd (__fish_test_get_command)

  if test -z "$cmd"
    return 1
  end

  contains -- "$cmd" $argv
end

complete -f -c test
complete -f -n '__fish_test_no_command' -c test -l option-aaa -s a -d 'Test option A'
complete -f -n '__fish_test_no_command' -c test -l option-bbb -s b -d 'Test option B'
complete -f -n '__fish_test_no_command' -c test -l option-ccc -d 'Test option B'

complete -f -n '__fish_test_no_command' -c test -a 'print' -d 'Print command'

complete -f -n '__fish_test_no_command' -c test -a 'clean' -d 'Clean command'
complete -f -n '__fish_test_using_command clean' -c test -l option-ddd -s e -d 'Test option D'
complete -f -n '__fish_test_using_command clean' -c test -l option-eee -s d -d 'Test option E'


`

const _RESULT2 = `# Completion for test
# This completion is automatically generated

function __fish_test_get_command
  set -l cmd (commandline -opc)

  if test (count $cmd) -gt 0
    set -e cmd[1]
  end

  set -l commands 
  set -l arg_opts 
  set -l skip_next
  set -l end_opts

  for token in $cmd
    if test -n "$skip_next"
      set -e skip_next
      continue
    end

    if test -z "$end_opts"
      if test "$token" = "--"
        set end_opts "true"
        continue
      end

      if string match -q -- '-*' "$token"
        if not string match -q -- '*=*' "$token"
          if contains -- "$token" $arg_opts
            set skip_next "true"
          end
        end
        continue
      end
    end

    if contains -- "$token" $commands
      printf '%s\n' "$token"
      return 0
    end

    return 1
  end

  return 1
end

function __fish_test_get_arg_count
  set -l cmd (commandline -opc)

  if test (count $cmd) -gt 0
    set -e cmd[1]
  end

  set -l commands 
  set -l arg_opts 
  set -l skip_next
  set -l end_opts
  set -l command_found
  set -l args

  if test (count $commands) -eq 0
    set command_found "true"
  end

  for token in $cmd
    if test -n "$skip_next"
      set -e skip_next
      continue
    end

    if test -z "$end_opts"
      if test "$token" = "--"
        set end_opts "true"
        continue
      end

      if string match -q -- '-*' "$token"
        if not string match -q -- '*=*' "$token"
          if contains -- "$token" $arg_opts
            set skip_next "true"
          end
        end
        continue
      end
    end

    if test -n "$command_found"
      set -a args "$token"
    else if contains -- "$token" $commands
      set command_found "true"
    end
  end

  printf '%s\n' (count $args)
end

function __fish_test_no_command
  set -l cmd (__fish_test_get_command)
  test -z "$cmd"
end

function __fish_test_using_command
  set -l cmd (__fish_test_get_command)

  if test -z "$cmd"
    return 1
  end

  contains -- "$cmd" $argv
end

complete -f -c test

`

// ////////////////////////////////////////////////////////////////////////////////// //

func Test(t *testing.T) { TestingT(t) }

type FishSuite struct{}

// ////////////////////////////////////////////////////////////////////////////////// //

var _ = Suite(&FishSuite{})

// ////////////////////////////////////////////////////////////////////////////////// //

func (s *FishSuite) TestGenerator(c *C) {
	data := Generate(genTestUsageInfo(), "test")

	c.Assert(data, Equals, _RESULT1)

	data = Generate(usage.NewInfo(""), "test")

	c.Assert(data, Equals, _RESULT2)
}

func (s *FishSuite) TestEscaping(c *C) {
	c.Assert(sanitizeIdentifier("my-App.v1_x"), Equals, "my_App_v1_x")
	c.Assert(sanitizeComment("a\nb\rc"), Equals, "a b c")
	c.Assert(cleanDescription("A {*b}bold{!}\nnext"), Equals, "A bold next")
	c.Assert(cleanDescription("a\tb\rc\x01d"), Equals, "a b cd")
	c.Assert(quoteFishArg("test"), Equals, "test")
	c.Assert(quoteFishArg(""), Equals, "''")
	c.Assert(quoteFishArg("a b"), Equals, "'a b'")
	c.Assert(escapeFishWord("print"), Equals, "print")
	c.Assert(escapeFishWord("sp ace"), Equals, `sp\ ace`)
	c.Assert(escapeFishWord("a$(id)'b"), Equals, `a\$\(id\)\'b`)

	info := usage.NewInfo("")

	info.AddCommand("run'me", "Run command")
	info.AddCommand("sp ace", "Space\ncommand")
	info.AddOption("o:out$(x)", "User's output\nnext", "file")
	info.BoundOptions("sp ace", "o:out$(x)")

	data := Generate(info, "my-app$(id)")

	c.Assert(strings.Contains(data, "function __fish_my_app__id__get_command"), Equals, true)
	c.Assert(strings.Contains(data, `-c 'my-app$(id)'`), Equals, true)
	c.Assert(strings.Contains(data, `-l 'out$(x)'`), Equals, true)
	c.Assert(strings.Contains(data, `-d 'User\'s output next'`), Equals, true)
	c.Assert(strings.Contains(data, `-a 'run\\\'me'`), Equals, true)
	c.Assert(strings.Contains(data, `-a 'sp\\ ace'`), Equals, true)
	c.Assert(strings.Contains(data, `-n '__fish_my_app__id__using_command sp\\ ace'`), Equals, true)
	c.Assert(strings.Contains(data, "# Completion for my-app$(id)\n"), Equals, true)
}

func (s *FishSuite) TestRuntimeSpecialCharacters(c *C) {
	info := usage.NewInfo("")

	info.AddCommand("sp ace", "Space command")
	info.AddCommand("run'me", "Quote command")
	info.AddOption("o:out$(x)", "User's output\nnext", "file")

	c.Assert(getFishCompletion(c, info, "mycmd "), DeepEquals,
		[]string{"run'me", "sp ace"})
	c.Assert(getFishCompletion(c, info, "mycmd --out"), DeepEquals,
		[]string{"--out$(x)"})
}

func (s *FishSuite) TestShortOptions(c *C) {
	info := usage.NewInfo("")

	info.AddOption("a:alpha", "Alpha")
	info.AddOption("nc:no-color", "No color")
	info.AddOption("xyz:multi-arg", "Multi arg", "file")

	data := Generate(info, "test")

	c.Assert(strings.Contains(data, "complete -f -n '__fish_test_no_command' -c test -l alpha -s a -d 'Alpha'"), Equals, true)
	c.Assert(strings.Contains(data, "complete -f -n '__fish_test_no_command' -c test -l no-color -o nc -d 'No color'"), Equals, true)
	c.Assert(strings.Contains(data, "complete -n '__fish_test_no_command' -c test -l multi-arg -o xyz -r -F -d 'Multi arg'"), Equals, true)

	c.Assert(getFishCompletion(c, info, "mycmd -"), DeepEquals,
		[]string{"--alpha", "--multi-arg", "--no-color", "-a", "-nc", "-xyz"})
	c.Assert(getFishCompletion(c, info, "mycmd -n"), DeepEquals,
		[]string{"-nc"})
}

func (s *FishSuite) TestFileCompletion(c *C) {
	c.Assert(hasRestArg([]string{"file", "?mode"}), Equals, false)
	c.Assert(hasRestArg([]string{"file…"}), Equals, true)
	c.Assert(hasRestArg([]string{"?files..."}), Equals, true)

	info := usage.NewInfo("", "file")

	data := Generate(info, "test")

	c.Assert(strings.Contains(data, "complete -f -c test\n"), Equals, true)
	c.Assert(strings.Contains(data, "complete -c test -n '__fish_test_no_command; and test (__fish_test_get_arg_count) -lt 1' -F\n"), Equals, true)
	c.Assert(strings.Contains(data, "function __fish_test_files"), Equals, false)

	info = usage.NewInfo("", "file…")

	data = Generate(info, "test")

	c.Assert(strings.Contains(data, "complete -c test -n '__fish_test_no_command' -F\n"), Equals, true)

	info = usage.NewInfo("", "file")

	info.AddCommand("print", "Print command")
	info.AddCommand("read", "Read file", "file")
	info.AddOption("d:dir", "Directory", "path")

	data = Generate(info, "test", "txt", "go")

	c.Assert(strings.Contains(data, "function __fish_test_files"), Equals, true)
	c.Assert(strings.Contains(data, "set -l patterns '*.txt' '*.go'"), Equals, true)
	c.Assert(strings.Contains(data, "complete -n '__fish_test_no_command' -c test -l dir -s d -r -f -a '(__fish_test_files)' -d 'Directory'"), Equals, true)
	c.Assert(strings.Contains(data, "using_command print; and test (__fish_test_get_arg_count) -lt 1"), Equals, true)
	c.Assert(strings.Contains(data, "using_command read; and test (__fish_test_get_arg_count) -lt 1"), Equals, true)
	c.Assert(strings.Contains(data, "-f -a '(__fish_test_files)'"), Equals, true)
}

func (s *FishSuite) TestRuntimeFileCompletion(c *C) {
	info := usage.NewInfo("", "file")

	c.Assert(getFishCompletion(c, info, "mycmd ", "txt"), DeepEquals,
		[]string{"a.txt", "c.TXT", "sub/"})
	c.Assert(getFishCompletion(c, info, "mycmd a", "txt"), DeepEquals,
		[]string{"a.txt"})
	c.Assert(getFishCompletion(c, info, "mycmd c", "txt"), DeepEquals,
		[]string{"c.TXT"})
	c.Assert(getFishCompletion(c, info, "mycmd b", "txt"), HasLen, 0)
	c.Assert(getFishCompletion(c, info, "mycmd ", "txt", "go"), DeepEquals,
		[]string{"a.txt", "b.go", "c.TXT", "sub/"})
	c.Assert(getFishCompletion(c, info, "mycmd "), DeepEquals,
		[]string{"a.txt", "b.go", "c.TXT", "sub/"})
	c.Assert(getFishCompletion(c, info, "mycmd a b", "txt"), HasLen, 0)

	info = usage.NewInfo("")

	info.AddCommand("print", "Print command")
	info.AddCommand("read", "Read file", "file")
	info.AddOption("d:dir", "Directory", "path")

	c.Assert(getFishCompletion(c, info, "mycmd print ", "txt"), HasLen, 0)
	c.Assert(getFishCompletion(c, info, "mycmd read ", "txt"), DeepEquals,
		[]string{"a.txt", "c.TXT", "sub/"})
	c.Assert(getFishCompletion(c, info, "mycmd read a", "txt"), DeepEquals,
		[]string{"a.txt"})
	c.Assert(getFishCompletion(c, info, "mycmd read a ", "txt"), HasLen, 0)
	c.Assert(getFishCompletion(c, info, "mycmd --dir a", "txt"), DeepEquals,
		[]string{"a.txt"})
	c.Assert(getFishCompletion(c, info, "mycmd --dir a"), DeepEquals,
		[]string{"a.txt"})

	info = usage.NewInfo("", "file")
	info.AddCommand("print", "Print command")

	c.Assert(getFishCompletion(c, info, "mycmd print a", "txt"), DeepEquals,
		[]string{"a.txt"})
}

func (s *FishSuite) TestOptionArgTokens(c *C) {
	info := usage.NewInfo("")

	info.AddOption("b:beta", "Beta", "file")
	info.AddOption("b:beta2", "Beta2", "file")
	info.AddOption("option-long", "Long option", "file")
	info.AddOption("o:output", "Output", "?mode")
	info.AddOption("n:no-color", "No color")

	data := Generate(info, "test")

	c.Assert(strings.Contains(data, "set -l arg_opts '--beta' '-b' '--beta2' '--option-long'"), Equals, true)
	c.Assert(strings.Contains(data, "complete -n '__fish_test_no_command' -c test -l beta -s b -r -F -d 'Beta'"), Equals, true)
	c.Assert(strings.Contains(data, "complete -n '__fish_test_no_command' -c test -l beta2 -s b -r -F -d 'Beta2'"), Equals, true)
	c.Assert(strings.Contains(data, "complete -n '__fish_test_no_command' -c test -l option-long -r -F -d 'Long option'"), Equals, true)
	c.Assert(strings.Contains(data, "complete -n '__fish_test_no_command' -c test -l output -s o -F -d 'Output'"), Equals, true)
	c.Assert(strings.Contains(data, "complete -f -n '__fish_test_no_command' -c test -l no-color -s n -d 'No color'"), Equals, true)
	c.Assert(quoteFishString("a'b\\c"), Equals, `'a\'b\\c'`)
}

func (s *FishSuite) TestCommandDetection(c *C) {
	info := usage.NewInfo("")

	info.AddCommand("print", "Print command")
	info.AddCommand("clean", "Clean command")
	info.AddOption("a:alpha", "Alpha option")
	info.AddOption("b:beta", "Beta option", "value")
	info.AddOption("d:delta", "Delta option")
	info.BoundOptions("clean", "d:delta")

	c.Assert(getFishCompletion(c, info, "mycmd "), DeepEquals, []string{"clean", "print"})
	c.Assert(getFishCompletion(c, info, "mycmd --alpha cl"), DeepEquals, []string{"clean"})
	c.Assert(getFishCompletion(c, info, "mycmd --alpha clean -"), DeepEquals, []string{"--delta", "-d"})
	c.Assert(getFishCompletion(c, info, "mycmd --beta value clean -"), DeepEquals, []string{"--delta", "-d"})
	c.Assert(getFishCompletion(c, info, "mycmd --beta=value clean -"), DeepEquals, []string{"--delta", "-d"})
	c.Assert(getFishCompletion(c, info, "mycmd --beta value -"), DeepEquals, []string{"--alpha", "--beta", "-a", "-b"})
	c.Assert(getFishCompletion(c, info, "mycmd -- cl"), DeepEquals, []string{"clean"})
}

// getFishCompletion sources generated fish completion and returns
// candidates for given command line
func getFishCompletion(c *C, info *usage.Info, line string, fileExt ...string) []string {
	if runtime.GOOS == "windows" {
		c.Skip("Fish runtime tests are not supported on Windows")
	}

	fishBin, err := exec.LookPath("fish")
	if err != nil {
		c.Skip("Fish is not available: " + err.Error())
	}

	dir := c.MkDir()
	workDir := filepath.Join(dir, "work")
	c.Assert(os.Mkdir(workDir, 0755), IsNil)
	c.Assert(os.WriteFile(filepath.Join(workDir, "a.txt"), nil, 0644), IsNil)
	c.Assert(os.WriteFile(filepath.Join(workDir, "b.go"), nil, 0644), IsNil)
	c.Assert(os.WriteFile(filepath.Join(workDir, "c.TXT"), nil, 0644), IsNil)
	c.Assert(os.Mkdir(filepath.Join(workDir, "sub"), 0755), IsNil)

	scriptPath := filepath.Join(dir, "completion.fish")
	script := Generate(info, "mycmd", fileExt...)
	c.Assert(os.WriteFile(scriptPath, []byte(script), 0644), IsNil)

	cmd := exec.Command(fishBin, "--no-config", "-c", "source $argv[1]; complete -C $argv[2]", scriptPath, line)
	cmd.Dir = workDir
	cmd.Env = append(os.Environ(), "TERM=dumb")

	out, err := cmd.CombinedOutput()
	c.Assert(err, IsNil, Commentf("Fish output:\n%s", out))

	var result []string

	for _, line := range strings.Split(strings.TrimSuffix(string(out), "\n"), "\n") {
		if line == "" {
			continue
		}

		result = append(result, strings.SplitN(line, "\t", 2)[0])
	}

	sort.Strings(result)

	return result
}

// ////////////////////////////////////////////////////////////////////////////////// //

func genTestUsageInfo() *usage.Info {
	info := usage.NewInfo("")

	info.AddCommand("print", "Print command")
	info.AddCommand("clean", "Clean command")

	info.AddOption("a:option-aaa", "Test option A")
	info.AddOption("b:option-bbb", "Test option B")
	info.AddOption("option-ccc", "Test option B")

	info.AddOption("e:option-ddd", "Test option D")
	info.AddOption("d:option-eee", "Test option E")

	info.BoundOptions("clean", "e:option-ddd", "d:option-eee", "option-hhh")

	return info
}
