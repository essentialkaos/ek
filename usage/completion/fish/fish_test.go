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
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/essentialkaos/ek/v14/options"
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
complete -f -n '__fish_test_no_command' -c test -l option-ccc -d 'Test option C'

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

func (s *FishSuite) TestSyntax(c *C) {
	if runtime.GOOS == "windows" {
		c.Skip("Fish syntax tests are not supported on Windows")
	}

	fishBin, err := exec.LookPath("fish")
	if err != nil {
		c.Skip("Fish is not available: " + err.Error())
	}

	var scripts []string

	scripts = append(scripts, Generate(genTestUsageInfo(), "test"))
	scripts = append(scripts, Generate(usage.NewInfo(""), "test"))
	scripts = append(scripts, Generate(usage.NewInfo("", "file"), "test", ""))
	scripts = append(scripts, Generate(usage.NewInfo("", "file"), "my-app", "txt", "go"))

	escInfo := usage.NewInfo("")

	escInfo.AddCommand("run'me", "Run\ncommand")
	escInfo.AddOption("o:out$(x)", "User's output\nnext", "file")

	scripts = append(scripts, Generate(escInfo, "my-app$(id)", "txt", "go"))

	optInfo := usage.NewInfo("")

	optInfo.AddCommand("clean", "Clean command")
	optInfo.AddOption("a:alpha", "Alpha")
	optInfo.BoundOptions("clean", "a:alpha")

	scripts = append(scripts, GenerateWithOptions(optInfo, options.Map{
		"a:alpha": {Type: options.BOOL, Alias: "x:extra", Conflicts: "a:alpha"},
	}, "test", "txt"))

	dir := c.MkDir()
	scriptPath := filepath.Join(dir, "completion.fish")

	for _, script := range scripts {
		c.Assert(strings.Contains(script, "\n\n\n"), Equals, false)
		c.Assert(strings.Contains(script, " \n"), Equals, false)
		c.Assert(os.WriteFile(scriptPath, []byte(script), 0644), IsNil)

		cmd := exec.Command(fishBin, "--no-config", "-n", scriptPath)
		out, err := cmd.CombinedOutput()
		c.Assert(err, IsNil, Commentf("Fish output:\n%s\nScript:\n%s", out, script))
	}
}

func (s *FishSuite) TestRuntimeOptionalAndTypes(c *C) {
	info := usage.NewInfo("")

	info.AddOption("M:mixed", "Mixed")
	info.AddOption("x:extra", "Extra with arg", "arg")
	info.AddOption("s:string", "String")
	info.AddOption("d:dir", "Directory", "?mode")

	opts := options.Map{
		"M:mixed":  {Type: options.MIXED},
		"x:extra":  {Type: options.BOOL},
		"s:string": {Type: options.STRING, Alias: "dest"},
		"d:dir":    {Type: options.STRING},
	}

	res := getFishCompletionWithOptions(c, info, opts, "mycmd --extra a", "txt")
	c.Assert(res, HasLen, 0)
	res = getFishCompletionWithOptions(c, info, opts, "mycmd --string a", "txt")
	c.Assert(slices.Contains(res, "a.txt"), Equals, true)
	res = getFishCompletionWithOptions(c, info, opts, "mycmd --dest a", "txt")
	c.Assert(slices.Contains(res, "a.txt"), Equals, true)
	res = getFishCompletionWithOptions(c, info, opts, "mycmd --dir=a", "txt")
	c.Assert(slices.Contains(res, "--dir=a.txt"), Equals, true)
	res = getFishCompletionWithOptions(c, info, opts, "mycmd --dir ", "txt")
	c.Assert(res, DeepEquals, []string{"a.txt", "c.TXT", "sub/"})
	res = getFishCompletionWithOptions(c, info, opts, "mycmd --dir --", "txt")
	c.Assert(slices.Contains(res, "--string"), Equals, true)
	res = getFishCompletionWithOptions(c, info, opts, "mycmd --mixed=a", "txt")
	c.Assert(slices.Contains(res, "--mixed=a.txt"), Equals, true)
	res = getFishCompletionWithOptions(c, info, opts, "mycmd --dest a -", "txt")
	c.Assert(slices.Contains(res, "--dest"), Equals, false)
	c.Assert(slices.Contains(res, "--string"), Equals, false)
	c.Assert(slices.Contains(res, "-s"), Equals, false)

	info = usage.NewInfo("", "file", "?mode")

	res = getFishCompletion(c, info, "mycmd ", "txt")
	c.Assert(slices.Contains(res, "a.txt"), Equals, true)
	res = getFishCompletion(c, info, "mycmd a ", "txt")
	c.Assert(slices.Contains(res, "c.TXT"), Equals, true)
	res = getFishCompletion(c, info, "mycmd a b ", "txt")
	c.Assert(res, HasLen, 0)

	info = usage.NewInfo("", "file…")

	res = getFishCompletion(c, info, "mycmd a ", "txt")
	c.Assert(slices.Contains(res, "c.TXT"), Equals, true)
}

func (s *FishSuite) TestRuntimeEndOfOptions(c *C) {
	info := usage.NewInfo("")

	info.AddCommand("clean", "Clean command", "file")
	info.AddOption("a:alpha", "Alpha")

	res := getFishCompletion(c, info, "mycmd -- clean a", "txt")
	c.Assert(slices.Contains(res, "a.txt"), Equals, true)

	res = getFishCompletion(c, info, "mycmd -- clean a ", "txt")
	c.Assert(res, HasLen, 0)

	res = getFishCompletion(c, info, "mycmd clean -- a", "txt")
	c.Assert(slices.Contains(res, "a.txt"), Equals, true)

	res = getFishCompletion(c, info, "mycmd -- -", "txt")
	c.Assert(res, HasLen, 0)

	res = getFishCompletion(c, info, "mycmd -- --alpha -", "txt")
	c.Assert(res, HasLen, 0)

	info = usage.NewInfo("", "file")

	res = getFishCompletion(c, info, "mycmd -- ", "txt")
	c.Assert(slices.Contains(res, "a.txt"), Equals, true)
	c.Assert(slices.Contains(res, "c.TXT"), Equals, true)
	c.Assert(slices.Contains(res, "sub/"), Equals, true)

	res = getFishCompletion(c, info, "mycmd -- a", "txt")
	c.Assert(slices.Contains(res, "a.txt"), Equals, true)

	res = getFishCompletion(c, info, "mycmd -- a ", "txt")
	c.Assert(res, HasLen, 0)
}

func (s *FishSuite) TestRuntimeOptionUsedEndOfOptions(c *C) {
	if runtime.GOOS == "windows" {
		c.Skip("Fish runtime tests are not supported on Windows")
	}

	fishBin, err := exec.LookPath("fish")
	if err != nil {
		c.Skip("Fish is not available: " + err.Error())
	}

	info := usage.NewInfo("")

	info.AddOption("a:alpha", "Alpha")

	opts := options.Map{
		"a:alpha": {Type: options.BOOL},
	}

	script := GenerateWithOptions(info, opts, "mycmd")
	script += "\ncomplete -f -c mycmd -n 'not __fish_mycmd_option_used --alpha' -a 'probe'\n"

	dir := c.MkDir()
	scriptPath := filepath.Join(dir, "completion.fish")
	c.Assert(os.WriteFile(scriptPath, []byte(script), 0644), IsNil)

	cmd := exec.Command(fishBin, "--no-config", "-c", "source $argv[1]; complete -C $argv[2]", scriptPath, "mycmd -- --alpha ")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	c.Assert(err, IsNil, Commentf("Fish output:\n%s", out))
	c.Assert(strings.Contains(string(out), "probe"), Equals, true)
}

func (s *FishSuite) TestRuntimeOptionUsedOptionValue(c *C) {
	info := usage.NewInfo("")

	info.AddOption("s:string", "String")
	info.AddOption("a:alpha", "Alpha")
	info.AddOption("b:beta", "Beta")

	opts := options.Map{
		"s:string": {Type: options.STRING, Alias: "dest"},
		"a:alpha":  {Type: options.BOOL, Conflicts: "b:beta"},
		"b:beta":   {Type: options.BOOL},
	}

	res := getFishCompletionWithOptions(c, info, opts, "mycmd --string --beta -")
	c.Assert(slices.Contains(res, "--alpha"), Equals, true)
	c.Assert(slices.Contains(res, "--beta"), Equals, true)
	c.Assert(slices.Contains(res, "--string"), Equals, false)

	res = getFishCompletionWithOptions(c, info, opts, "mycmd --dest --beta -")
	c.Assert(slices.Contains(res, "--alpha"), Equals, true)
	c.Assert(slices.Contains(res, "--beta"), Equals, true)
	c.Assert(slices.Contains(res, "--string"), Equals, false)

	res = getFishCompletionWithOptions(c, info, opts, "mycmd --string --alpha -")
	c.Assert(slices.Contains(res, "--alpha"), Equals, true)
	c.Assert(slices.Contains(res, "--beta"), Equals, true)

	res = getFishCompletionWithOptions(c, info, opts, "mycmd --string=--beta -")
	c.Assert(slices.Contains(res, "--alpha"), Equals, true)
	c.Assert(slices.Contains(res, "--beta"), Equals, true)
	c.Assert(slices.Contains(res, "--string"), Equals, false)

	data := GenerateWithOptions(info, opts, "test")
	c.Assert(strings.Count(data, "set -l arg_opts '--string' '-s' '--dest'"), Equals, 3)
}

func (s *FishSuite) TestRuntimeOptionUsedEquals(c *C) {
	info := usage.NewInfo("")

	info.AddOption("a:alpha", "Alpha", "arg")
	info.AddOption("b:beta", "Beta")

	opts := options.Map{
		"a:alpha": {Type: options.STRING, Conflicts: "b:beta"},
		"b:beta":  {Type: options.BOOL},
	}

	res := getFishCompletionWithOptions(c, info, opts, "mycmd --alpha=value -", "txt")
	c.Assert(slices.Contains(res, "--beta"), Equals, false)
	c.Assert(slices.Contains(res, "-b"), Equals, false)
}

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
	c.Assert(quoteFishArg("%self"), Equals, "'%self'")
	c.Assert(escapeFishWord("%self"), Equals, `\%self`)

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

	info = usage.NewInfo("")

	info.AddCommand("%self", "Self command")
	info.AddOption("o:%out", "Output option", "%arg")

	data = Generate(info, "test")

	c.Assert(strings.Contains(data, `-a '\\%self'`), Equals, true)
	c.Assert(strings.Contains(data, `-l '%out'`), Equals, true)
	c.Assert(strings.Contains(data, `\%self`), Equals, true)
	c.Assert(strings.Contains(data, `\%arg`), Equals, true)

	info = usage.NewInfo("")
	info.AddOption("o:out", "Use {{COMPNAME_SAFE}} and {{COMPNAME}}")

	data = Generate(info, "myapp")

	c.Assert(strings.Contains(data, `-d 'Use {{COMPNAME_SAFE}} and {{COMPNAME}}'`), Equals, true)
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
	c.Assert(strings.Contains(data, "complete -n '__fish_test_no_command' -c test -l multi-arg -o xyz -r -f -a '(__fish_test_files file)' -d 'Multi arg'"), Equals, true)

	c.Assert(getFishCompletion(c, info, "mycmd -"), DeepEquals,
		[]string{"--alpha", "--multi-arg", "--no-color", "-a", "-nc", "-xyz"})
	c.Assert(getFishCompletion(c, info, "mycmd -n"), DeepEquals,
		[]string{"-nc"})
}

func (s *FishSuite) TestFilePatterns(c *C) {
	c.Assert(extToRegex("txt"), Equals, `.*\.txt$`)
	c.Assert(extToRegex("tar.gz"), Equals, `.*\.tar\.gz$`)
	c.Assert(extToRegex("[sr]pm"), Equals, `.*\.[sr]pm$`)
	c.Assert(extToRegex("[!x]pm"), Equals, `.*\.[^x]pm$`)
	c.Assert(extToRegex("a?c"), Equals, `.*\.a.c$`)
	c.Assert(extToRegex("a*c"), Equals, `.*\.a.*c$`)
	c.Assert(extToRegex("a+b(c)"), Equals, `.*\.a\+b\(c\)$`)
	c.Assert(extToRegex("[broken"), Equals, `.*\.\[broken$`)
	c.Assert(extToRegex("[]"), Equals, `.*\.\[\]$`)
	c.Assert(extToRegex("[!]"), Equals, `.*\.\[!\]$`)
	c.Assert(extToRegex("[]a]"), Equals, `.*\.[\]a]$`)
	c.Assert(extToRegex(`[\]]`), Equals, `.*\.[\]]$`)
	c.Assert(extToRegex("[a-c]"), Equals, `.*\.[a-c]$`)
	c.Assert(genFilePatterns([]string{"txt", "txt", "go", ""}), DeepEquals,
		[]string{`'.*\\.txt$'`, `'.*\\.go$'`})
	c.Assert(strings.Contains(Generate(usage.NewInfo(""), "test", "txt"), "function __fish_test_files"), Equals, false)
}

func (s *FishSuite) TestFileCompletion(c *C) {
	c.Assert(hasRestArg([]string{"file", "?mode"}), Equals, false)
	c.Assert(hasRestArg([]string{"file…"}), Equals, true)
	c.Assert(hasRestArg([]string{"?files..."}), Equals, true)
	c.Assert(cleanArgPlaceholder("file"), Equals, "file")
	c.Assert(cleanArgPlaceholder("?file..."), Equals, "file")
	c.Assert(cleanArgPlaceholder("file…"), Equals, "file")
	c.Assert(cleanArgPlaceholder("file\targ"), Equals, "file arg")
	c.Assert(cleanArgPlaceholder("file\narg"), Equals, "file arg")
	c.Assert(cleanArgPlaceholder("file\x01arg"), Equals, "filearg")
	c.Assert(cleanArgPlaceholder("?{*}file{!}"), Equals, "file")

	info := usage.NewInfo("", "file")

	data := Generate(info, "test")

	c.Assert(strings.Contains(data, "complete -f -c test\n"), Equals, true)
	c.Assert(strings.Contains(data, "complete -c test -n '__fish_test_no_command; and test (__fish_test_get_arg_count) -eq 0' -f -a '(__fish_test_files file)'\n"), Equals, true)
	c.Assert(strings.Contains(data, "function __fish_test_files"), Equals, true)

	info = usage.NewInfo("", "file…")

	data = Generate(info, "test")

	c.Assert(strings.Contains(data, "complete -c test -n '__fish_test_no_command; and test (__fish_test_get_arg_count) -ge 0' -f -a '(__fish_test_files file)'\n"), Equals, true)

	info = usage.NewInfo("", "file")

	info.AddCommand("print", "Print command")
	info.AddCommand("read", "Read file", "file")
	info.AddOption("d:dir", "Directory", "path")

	data = Generate(info, "test", "txt", "go")

	c.Assert(strings.Contains(data, "function __fish_test_files"), Equals, true)
	c.Assert(strings.Contains(data, `set -l patterns '.*\\.txt$' '.*\\.go$'`), Equals, true)
	c.Assert(strings.Contains(Generate(info, "test", ""), "set -l patterns\n"), Equals, true)
	c.Assert(strings.Contains(data, "complete -n '__fish_test_no_command' -c test -l dir -s d -r -f -a '(__fish_test_files path)' -d 'Directory'"), Equals, true)
	c.Assert(strings.Contains(data, "using_command print; and test (__fish_test_get_arg_count) -eq 0"), Equals, true)
	c.Assert(strings.Contains(data, "using_command read; and test (__fish_test_get_arg_count) -eq 0"), Equals, true)
	c.Assert(strings.Contains(data, "-f -a '(__fish_test_files file)'"), Equals, true)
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
	c.Assert(getFishCompletion(c, info, "mycmd ", "[tT]xt"), DeepEquals,
		[]string{"a.txt", "c.TXT", "sub/"})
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

func (s *FishSuite) TestRuntimeFileHelperSpecialCharacters(c *C) {
	if runtime.GOOS == "windows" {
		c.Skip("Fish runtime tests are not supported on Windows")
	}

	fishBin, err := exec.LookPath("fish")
	if err != nil {
		c.Skip("Fish is not available: " + err.Error())
	}

	info := usage.NewInfo("", "file")
	files := []string{`a$b.txt`, `(x).txt`, "foo bar.txt"}

	run := func(token string) []string {
		dir := c.MkDir()
		workDir := filepath.Join(dir, "work")
		c.Assert(os.Mkdir(workDir, 0755), IsNil)

		for _, file := range files {
			c.Assert(os.WriteFile(filepath.Join(workDir, file), nil, 0644), IsNil)
		}

		scriptPath := filepath.Join(dir, "completion.fish")
		c.Assert(os.WriteFile(scriptPath, []byte(Generate(info, "mycmd", "txt")), 0644), IsNil)

		fishScript := `function commandline
  switch "$argv[1]"
  case -ct
    printf '%s\n' "$TEST_CT"
  case -opc
    printf '%s\n' mycmd
  end
end
source $argv[1]
__fish_mycmd_files`

		cmd := exec.Command(fishBin, "--no-config", "-c", fishScript, scriptPath)
		cmd.Dir = workDir
		cmd.Env = append(os.Environ(), "TERM=dumb", "TEST_CT="+token)

		out, err := cmd.CombinedOutput()
		c.Assert(err, IsNil, Commentf("Fish output:\n%s", out))

		var result []string

		for _, line := range strings.Split(strings.TrimSuffix(string(out), "\n"), "\n") {
			if line != "" {
				result = append(result, line)
			}
		}

		sort.Strings(result)

		return result
	}

	c.Assert(run(`a$b`), DeepEquals, []string{`a$b.txt`})
	c.Assert(run(`(x`), DeepEquals, []string{`(x).txt`})
	c.Assert(run(`foo\ b`), DeepEquals, []string{"foo bar.txt"})
	c.Assert(run(`"foo b"`), DeepEquals, []string{"foo bar.txt"})
}

func (s *FishSuite) TestBoundOptions(c *C) {
	info := usage.NewInfo("")

	info.AddCommand("clean", "Clean command")
	info.AddCommand("run", "Run command")
	info.AddOption("a:alpha", "Alpha")
	info.AddOption("b:beta", "Beta")

	info.BoundOptions("clean", "a:alpha", "a:alpha", "unknown")
	info.BoundOptions("run", "unknown")

	bound := getBoundOptions(info.GetCommand("clean"), info)
	c.Assert(bound, HasLen, 1)
	c.Assert(bound[0].Long, Equals, "alpha")

	data := Generate(info, "test")

	c.Assert(strings.Contains(data, "complete -f -n '__fish_test_using_command clean' -c test -l alpha -s a -d 'Alpha'"), Equals, true)
	c.Assert(strings.Count(data, "-l alpha"), Equals, 1)
	c.Assert(strings.Contains(data, "clean' -d 'Clean command'\ncomplete -f -n '__fish_test_using_command clean'"), Equals, true)
	c.Assert(strings.Contains(data, "using_command run"), Equals, false)
	c.Assert(strings.Contains(data, "unknown"), Equals, false)
}

func (s *FishSuite) TestOptionsMap(c *C) {
	info := usage.NewInfo("")

	info.AddOption("h:help", "Help")
	info.AddOption("a:alpha", "Alpha")
	info.AddOption("b:beta", "Beta")
	info.AddOption("m:mode", "Mode")
	info.AddOption("x:extra", "Extra with arg", "arg")
	info.AddOption("s:string", "String")
	info.AddOption("M:mixed", "Mixed")
	info.AddOption("d:dir", "Directory", "?mode")

	opts := options.Map{
		"h:help":   {Type: options.BOOL, Alias: "u:usage about"},
		"a:alpha":  {Type: options.BOOL, Alias: "e:extra-opt", Conflicts: "b:beta"},
		"b:beta":   {Type: options.BOOL},
		"m:mode":   {Type: options.BOOL, Mergeable: true},
		"x:extra":  {Type: options.BOOL},
		"s:string": {Type: options.STRING, Alias: "dest"},
		"M:mixed":  {Type: options.MIXED},
		"d:dir":    {Type: options.STRING},
	}

	data := GenerateWithOptions(info, opts, "test", "txt")

	c.Assert(strings.Contains(data, "function __fish_test_option_used"), Equals, true)
	c.Assert(strings.Contains(data, "set -l arg_opts '--string' '-s' '--dest'"), Equals, true)
	c.Assert(strings.Contains(data, "complete -f -n '__fish_test_no_command; and not __fish_test_option_used --help -h --usage -u --about' -c test -l help -s h -d 'Help'"), Equals, true)
	c.Assert(strings.Contains(data, "complete -f -n '__fish_test_no_command; and not __fish_test_option_used --help -h --usage -u --about' -c test -l usage -s u -d 'Help'"), Equals, true)
	c.Assert(strings.Contains(data, "complete -f -n '__fish_test_no_command; and not __fish_test_option_used --help -h --usage -u --about' -c test -l about -d 'Help'"), Equals, true)
	c.Assert(strings.Contains(data, "complete -f -n '__fish_test_no_command; and not __fish_test_option_used --alpha -a --extra-opt -e --beta -b' -c test -l alpha -s a -d 'Alpha'"), Equals, true)
	c.Assert(strings.Contains(data, "complete -f -n '__fish_test_no_command; and not __fish_test_option_used --beta -b --alpha -a --extra-opt -e' -c test -l beta -s b -d 'Beta'"), Equals, true)
	c.Assert(strings.Contains(data, "complete -f -n '__fish_test_no_command' -c test -l mode -s m -d 'Mode'"), Equals, true)
	c.Assert(strings.Contains(data, "complete -f -n '__fish_test_no_command; and not __fish_test_option_used --extra -x' -c test -l extra -s x -d 'Extra with arg'"), Equals, true)
	c.Assert(strings.Contains(data, `complete -n '__fish_test_no_command; and begin; not string match -q -- \'-*\' (commandline -ct); or not __fish_test_option_used --string -s --dest; end' -c test -l string -s s -r -f -a '(__fish_test_files)' -d 'String'`), Equals, true)
	c.Assert(strings.Contains(data, `complete -n '__fish_test_no_command; and begin; not string match -q -- \'-*\' (commandline -ct); or not __fish_test_option_used --mixed -M; end' -c test -l mixed -s M -r -f -a '(__fish_test_files)' -d 'Mixed'`), Equals, true)
	c.Assert(strings.Contains(data, `complete -n '__fish_test_no_command; and begin; not string match -q -- \'-*\' (commandline -ct); or not __fish_test_option_used --dir -d; end' -c test -l dir -s d -r -f -a '(__fish_test_files mode)' -d 'Directory'`), Equals, true)
	c.Assert(strings.Contains(data, `set -l patterns '.*\\.txt$'`), Equals, true)
}

func (s *FishSuite) TestRuntimeOptionsMap(c *C) {
	info := usage.NewInfo("")

	info.AddOption("h:help", "Help")
	info.AddOption("a:alpha", "Alpha")
	info.AddOption("b:beta", "Beta")
	info.AddOption("g:gamma", "Gamma")
	info.AddOption("m:mode", "Mode")
	info.AddOption("s:string", "String")
	info.AddOption("x:extra", "Extra", "arg")

	opts := options.Map{
		"h:help":   {Type: options.BOOL, Alias: "u:usage about"},
		"a:alpha":  {Type: options.BOOL, Alias: "e:extra-opt", Conflicts: "b:beta"},
		"b:beta":   {Type: options.BOOL},
		"g:gamma":  {Type: options.BOOL},
		"m:mode":   {Type: options.BOOL, Mergeable: true},
		"s:string": {Type: options.STRING, Alias: "dest"},
		"x:extra":  {Type: options.BOOL},
	}

	res := getFishCompletionWithOptions(c, info, opts, "mycmd --us")
	c.Assert(slices.Contains(res, "--usage"), Equals, true)

	res = getFishCompletionWithOptions(c, info, opts, "mycmd --ab")
	c.Assert(slices.Contains(res, "--about"), Equals, true)

	res = getFishCompletionWithOptions(c, info, opts, "mycmd --alpha -")
	c.Assert(slices.Contains(res, "--alpha"), Equals, false)
	c.Assert(slices.Contains(res, "--extra-opt"), Equals, false)
	c.Assert(slices.Contains(res, "--beta"), Equals, false)
	c.Assert(slices.Contains(res, "-b"), Equals, false)
	c.Assert(slices.Contains(res, "--gamma"), Equals, true)

	res = getFishCompletionWithOptions(c, info, opts, "mycmd -e -")
	c.Assert(slices.Contains(res, "--alpha"), Equals, false)
	c.Assert(slices.Contains(res, "--beta"), Equals, false)
	c.Assert(slices.Contains(res, "--extra-opt"), Equals, false)

	res = getFishCompletionWithOptions(c, info, opts, "mycmd --beta -")
	c.Assert(slices.Contains(res, "--alpha"), Equals, false)
	c.Assert(slices.Contains(res, "--extra-opt"), Equals, false)
	c.Assert(slices.Contains(res, "-e"), Equals, false)
	c.Assert(slices.Contains(res, "--beta"), Equals, false)
	c.Assert(slices.Contains(res, "--gamma"), Equals, true)

	res = getFishCompletionWithOptions(c, info, opts, "mycmd --mode -")
	c.Assert(slices.Contains(res, "--mode"), Equals, true)
	c.Assert(slices.Contains(res, "-m"), Equals, true)

	res = getFishCompletionWithOptions(c, info, opts, "mycmd --string a", "txt")
	c.Assert(slices.Contains(res, "a.txt"), Equals, true)

	info = usage.NewInfo("")
	info.AddCommand("clean", "Clean command")
	info.AddOption("s:size", "Size", "size")
	info.AddOption("c:color", "Color")
	info.BoundOptions("clean", "s:size", "c:color")

	opts = options.Map{"s:size": {Type: options.STRING, Alias: "z:size"}}

	res = getFishCompletionWithOptions(c, info, opts, "mycmd clean -")
	c.Assert(slices.Contains(res, "--size"), Equals, true)
	c.Assert(slices.Contains(res, "-s"), Equals, true)
	c.Assert(slices.Contains(res, "-z"), Equals, true)

	res = getFishCompletionWithOptions(c, info, opts, "mycmd -z 10 clean -")
	c.Assert(slices.Contains(res, "--size"), Equals, false)
	c.Assert(slices.Contains(res, "--color"), Equals, true)
}

func (s *FishSuite) TestRuntimeFilePrefixStripping(c *C) {
	info := usage.NewInfo("", "file")

	info.AddOption("a:alpha", "Alpha", "value")

	opts := options.Map{"a:alpha": {Type: options.STRING}}
	files := []string{"foo.txt", "-a=foo.txt"}

	res := getFishCompletionWithFixtures(c, info, opts, files, "mycmd -- -a=foo", "txt")
	c.Assert(slices.Contains(res, "-a=foo.txt"), Equals, true)
	c.Assert(slices.Contains(res, "foo.txt"), Equals, false)

	res = getFishCompletionWithFixtures(c, info, opts, files, "mycmd --alpha=foo", "txt")
	c.Assert(slices.Contains(res, "--alpha=foo.txt"), Equals, true)
}

func (s *FishSuite) TestOptionsMapEdges(c *C) {
	c.Assert(getOptionFullName(&usage.Option{Long: "foo"}), Equals, "foo")
	c.Assert(dedupeOptionRefs([]optionRef{
		{long: "alpha", short: "a"},
		{long: "alpha", short: "a"},
	}), DeepEquals, []optionRef{{long: "alpha", short: "a"}})
	c.Assert(dedupeOptionRefs([]optionRef{
		{long: "alpha", short: "a"},
		{long: "alpha", short: "z"},
	}), DeepEquals, []optionRef{
		{long: "alpha", short: "a"},
		{long: "alpha", short: "z"},
	})
	c.Assert(optionRefTokens([]optionRef{
		{long: "a"},
		{long: "a", short: "a"},
		{long: "a", short: "a"},
	}), DeepEquals, []string{"--a", "-a"})
	c.Assert(parseOptionList([]string{"x"}), DeepEquals, []string{"x"})

	conflicts := getConflictMap(options.Map{
		"":        {Conflicts: "missing"},
		"a:alpha": {Conflicts: []string{"a:alpha", "b:beta", "b:beta", "missing", ""}, Alias: "x:extra x:extra"},
		"b:beta":  nil,
		"c:gamma": {Conflicts: "a:alpha"},
	})

	c.Assert(conflicts["alpha"], DeepEquals, []optionRef{
		{long: "beta", short: "b"},
		{long: "gamma", short: "c"},
		{long: "missing"},
	})
	c.Assert(conflicts["beta"], DeepEquals, []optionRef{
		{long: "alpha", short: "a"},
		{long: "extra", short: "x"},
	})
	c.Assert(conflicts["missing"], DeepEquals, []optionRef{
		{long: "alpha", short: "a"},
		{long: "extra", short: "x"},
	})
	c.Assert(conflicts["gamma"], DeepEquals, []optionRef{
		{long: "alpha", short: "a"},
		{long: "extra", short: "x"},
	})

	conflicts = getConflictMap(options.Map{
		"a:alpha": {Conflicts: "b:beta"},
		"b:beta":  {Alias: "x:alpha"},
	})

	c.Assert(conflicts["alpha"], DeepEquals, []optionRef{
		{long: "beta", short: "b"},
	})

	conflicts = getConflictMap(options.Map{
		"a:alpha": {Conflicts: "s:size"},
		"s:size":  {Alias: "z:size"},
	})

	c.Assert(conflicts["alpha"], DeepEquals, []optionRef{
		{long: "size", short: "s"},
		{long: "size", short: "z"},
	})

	opt := &usage.Option{Long: "alpha", Short: "a"}

	c.Assert(genOptionCondition(opt, &options.V{Type: options.BOOL}, nil, "", false, "test"), Equals,
		"__fish_test_no_command; and not __fish_test_option_used --alpha -a")
	c.Assert(genOptionCondition(opt, &options.V{Type: options.BOOL}, map[string][]optionRef{
		"alpha": {{long: "alpha", short: "a"}},
	}, "clean", false, "test"), Equals,
		"__fish_test_using_command clean; and not __fish_test_option_used --alpha -a")
	c.Assert(genOptionCompletion(&usage.Option{Short: "a"}, nil, nil, "test", "", nil, "test"), Equals, "")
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
	c.Assert(strings.Contains(data, "complete -n '__fish_test_no_command' -c test -l beta -s b -r -f -a '(__fish_test_files file)' -d 'Beta'"), Equals, true)
	c.Assert(strings.Contains(data, "complete -n '__fish_test_no_command' -c test -l beta2 -s b -r -f -a '(__fish_test_files file)' -d 'Beta2'"), Equals, true)
	c.Assert(strings.Contains(data, "complete -n '__fish_test_no_command' -c test -l option-long -r -f -a '(__fish_test_files file)' -d 'Long option'"), Equals, true)
	c.Assert(strings.Contains(data, "complete -n '__fish_test_no_command' -c test -l output -s o -r -f -a '(__fish_test_files mode)' -d 'Output'"), Equals, true)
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
	return getFishCompletionWithOptions(c, info, nil, line, fileExt...)
}

// getFishCompletionWithOptions sources generated fish completion with options
// map and returns candidates for given command line
func getFishCompletionWithOptions(c *C, info *usage.Info, opts options.Map, line string, fileExt ...string) []string {
	return getFishCompletionWithFixtures(c, info, opts, nil, line, fileExt...)
}

// getFishCompletionWithFixtures sources generated fish completion with extra
// fixture files and returns candidates for given command line
func getFishCompletionWithFixtures(c *C, info *usage.Info, opts options.Map, files []string, line string, fileExt ...string) []string {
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

	for _, file := range files {
		c.Assert(os.WriteFile(filepath.Join(workDir, file), nil, 0644), IsNil)
	}

	scriptPath := filepath.Join(dir, "completion.fish")
	script := GenerateWithOptions(info, opts, "mycmd", fileExt...)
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
	info.AddOption("option-ccc", "Test option C")

	info.AddOption("e:option-ddd", "Test option D")
	info.AddOption("d:option-eee", "Test option E")

	info.BoundOptions("clean", "e:option-ddd", "d:option-eee", "option-hhh")

	return info
}
