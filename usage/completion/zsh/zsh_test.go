package zsh

// ////////////////////////////////////////////////////////////////////////////////// //
//                                                                                    //
//                         Copyright (c) 2026 ESSENTIAL KAOS                          //
//      Apache License, Version 2.0 <https://www.apache.org/licenses/LICENSE-2.0>     //
//                                                                                    //
// ////////////////////////////////////////////////////////////////////////////////// //

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/essentialkaos/ek/v14/options"
	"github.com/essentialkaos/ek/v14/usage"

	. "github.com/essentialkaos/check"
)

// ////////////////////////////////////////////////////////////////////////////////// //

const _RESULT = `#compdef test

# This completion is automatically generated

_test() {
  local ret=1
  local -a context line state state_descr
  local -A opt_args

  _arguments -S \
    '(-a --option-aaa)'{-a=,--option-aaa=}'[Test option A]: :_files -g "*.(#i)txt"' \
    '(-b --option-bbb)'{-b,--option-bbb}'[Test option B]' \
    '(--option-ccc -e --option-eee)'--option-ccc='[Test option C]:file:_files -g "*.(#i)txt"' \
    '1: :_test_cmds' \
    '*:: :->cmd_args' && ret=0

  if [[ $state == cmd_args ]]; then
    case $words[1] in
      'clean')
        _arguments -S \
          '(-d --option-ddd -e --option-eee)'{-d,--option-ddd}'[Test option D]' \
          '(-e --option-eee --option-ccc -d --option-ddd)'{-e=,--option-eee=}'[Test option E]: :_files -g "*.(#i)txt"' \
          '*:file…:_files -g "*.(#i)txt"' && ret=0
        ;;
      *)
        _arguments -S \
          '*:file…:_files -g "*.(#i)txt"' && ret=0
        ;;
    esac
    return ret
  fi

  return ret
}

_test_cmds() {
  local -a commands
  commands=(
    'print:Print command'
    'clean:Clean command'
  )
  _describe 'command' commands
}

_test "$@"
`

// ////////////////////////////////////////////////////////////////////////////////// //

const _ZSH_DRIVER = `zmodload zsh/zpty || { print -r -- '<<ERR>>zpty'; exit 92 }

cmdname="$1"
fpathdir="$2"
dumpfile="$3"
keys="$4"

zpty -b z 'zsh -f -i'
zpty -w z "PROMPT='<<P>> '; RPROMPT=''; fpath=($fpathdir \$fpath); autoload -Uz compinit; compinit -u -d $dumpfile; ${cmdname}() { :; }; compdef _${cmdname} ${cmdname}; bindkey -e"$'\n'

wait_prompt() {
  local deadline=$((SECONDS + 5)) chunk acc=""

  while (( SECONDS < deadline )); do
    while zpty -r -t z chunk 2>/dev/null; do
      acc+=$chunk
    done

    if [[ $acc == *'<<P>>'* ]]; then
      return 0
    fi

    sleep 0.02
  done

  return 1
}

wait_prompt || { print -r -- '<<ERR>>init'; zpty -d z; exit 1 }

zpty -w -n z "$keys"$'\t'

out=""
idle=0
deadline=$((SECONDS + 5))

while (( SECONDS < deadline )); do
  got=0

  while zpty -r -t z chunk 2>/dev/null; do
    out+=$chunk
    got=1
  done

  if (( got )); then
    idle=0
  else
    idle=$((idle + 1))
  fi

  if (( idle >= 6 )); then
    break
  fi

  sleep 0.05
done

print -r -- "<<OUT>>${out}<<END>>"
zpty -d z
`

// ////////////////////////////////////////////////////////////////////////////////// //

func Test(t *testing.T) { TestingT(t) }

type ZSHSuite struct{}

// ////////////////////////////////////////////////////////////////////////////////// //

var _ = Suite(&ZSHSuite{})

// ////////////////////////////////////////////////////////////////////////////////// //

func (s *ZSHSuite) TestGenerator(c *C) {
	data := Generate(genTestUsageInfo(), genTestOptionsWithString(), "test", "txt")
	c.Assert(data, Equals, _RESULT)

	data = Generate(genTestUsageInfo(), genTestOptionsWithSlice(), "test", "txt")
	c.Assert(data, Equals, _RESULT)
}

func (s *ZSHSuite) TestAuxi(c *C) {
	info := usage.NewInfo("")

	c.Assert(genCommandsHandlers(info, nil, ""), Equals, "")
	c.Assert(genCommandsFunc(info), Equals, "")

	c.Assert(buildFileGlob(nil), Equals, "")
	c.Assert(buildFileGlob([]string{""}), Equals, "")
	c.Assert(buildFileGlob([]string{"txt"}), Equals, "*.(#i)txt")
	c.Assert(buildFileGlob([]string{"txt", "", "md"}), Equals, "*.(#i)(txt|md)")

	c.Assert(genFilesSpec(info, ""), Equals, "")
	c.Assert(genFilesSpec(info, "*.(#i)txt"), Equals, "")
	c.Assert(strings.Contains(Generate(info, nil, "test"), `    '*: :' && ret=0`), Equals, true)

	info = usage.NewInfo("", "files")

	c.Assert(genFilesSpec(info, "*.(#i)txt"), Equals, `'1:files:_files -g "*.(#i)txt"'`)
	c.Assert(genFilesSpec(info, ""), Equals, `'1:files:_files'`)

	data := Generate(info, nil, "test", "txt")
	c.Assert(strings.Contains(data, `    '1:files:_files -g "*.(#i)txt"' && ret=0`), Equals, true)

	data = Generate(info, nil, "test", "txt", "md")
	c.Assert(strings.Contains(data, `    '1:files:_files -g "*.(#i)(txt|md)"' && ret=0`), Equals, true)

	info.AddCommand("clean", "Clean command")
	data = Generate(info, nil, "test", "txt")

	c.Assert(strings.Contains(data, `    '1: :_test_cmds' \`), Equals, true)
	c.Assert(strings.Contains(data, `    '1:files:_files -g "*.(#i)txt"' && ret=0`), Equals, true)
}

func (s *ZSHSuite) TestCommandHandlers(c *C) {
	info := usage.NewInfo("")

	info.AddCommand("clean", "Clean command")
	info.AddCommand("run", "Run command")
	info.AddOption("d:dir", "Directory", "dir")

	info.BoundOptions("clean", "unknown")
	info.BoundOptions("run", "unknown")

	c.Assert(isCommandHandlersRequired(info), Equals, false)
	c.Assert(genCommandsHandlers(info, nil, ""), Equals, "")

	info.BoundOptions("clean", "d:dir", "d:dir", "unknown")

	c.Assert(isCommandHandlersRequired(info), Equals, true)
	c.Assert(genCommandsHandlers(info, nil, ""), Equals,
		"\n"+
			"  if [[ $state == cmd_args ]]; then\n"+
			"    case $words[1] in\n"+
			"      'clean')\n"+
			"        _arguments -S \\\n"+
			"          '(-d --dir)'{-d=,--dir=}'[Directory]:dir:_files' && ret=0\n"+
			"        ;;\n"+
			"    esac\n"+
			"    return ret\n"+
			"  fi\n")
}

func (s *ZSHSuite) TestRuntimeCompletions(c *C) {
	info := usage.NewInfo("", "file")

	info.AddCommand("print", "Print command")
	info.AddCommand("clean", "Clean command")

	info.AddOption("a:alpha", "Alpha option")
	info.AddOption("d:dir", "Directory", "dir")
	info.AddOption("g:gamma", "Gamma option")
	info.AddOption("m:mode", "Mode option", "?mode")
	info.AddOption("q:quote", "Don't fail [now]")

	info.BoundOptions("clean", "g:gamma")

	opts := options.Map{
		"a:alpha": {Type: options.BOOL, Alias: "x:extra"},
		"d:dir":   {},
		"g:gamma": {},
		"m:mode":  {Type: options.MIXED},
		"q:quote": {Type: options.BOOL},
	}

	out := getRuntimeCompletion(c, info, opts, "mycmd", "mycmd cl", "txt")
	c.Assert(strings.Contains(out, "mycmd clean"), Equals, true, Commentf("zsh output:\n%s", out))

	out = getRuntimeCompletion(c, info, opts, "mycmd", "mycmd --al", "txt")
	c.Assert(strings.Contains(out, "mycmd --alpha"), Equals, true, Commentf("zsh output:\n%s", out))

	out = getRuntimeCompletion(c, info, opts, "mycmd", "mycmd --ex", "txt")
	c.Assert(strings.Contains(out, "mycmd --extra"), Equals, true, Commentf("zsh output:\n%s", out))

	out = getRuntimeCompletion(c, info, opts, "mycmd", "mycmd print a", "txt")
	c.Assert(strings.Contains(out, "mycmd print a.txt"), Equals, true, Commentf("zsh output:\n%s", out))

	out = getRuntimeCompletion(c, info, opts, "mycmd", "mycmd print c", "txt")
	c.Assert(strings.Contains(out, "mycmd print c.TXT"), Equals, true, Commentf("zsh output:\n%s", out))

	out = getRuntimeCompletion(c, info, opts, "mycmd", "mycmd --dir a", "txt")
	c.Assert(strings.Contains(out, "mycmd --dir a.txt"), Equals, true, Commentf("zsh output:\n%s", out))

	out = getRuntimeCompletion(c, info, opts, "mycmd", "mycmd clean --ga", "txt")
	c.Assert(strings.Contains(out, "mycmd clean --gamma"), Equals, true, Commentf("zsh output:\n%s", out))

	out = getRuntimeCompletion(c, info, opts, "mycmd", "mycmd --mo", "txt")
	c.Assert(strings.Contains(out, "mycmd --mode"), Equals, true, Commentf("zsh output:\n%s", out))

	out = getRuntimeCompletion(c, info, opts, "mycmd", "mycmd --qu", "txt")
	c.Assert(strings.Contains(out, "mycmd --quote"), Equals, true, Commentf("zsh output:\n%s", out))

	out = getRuntimeCompletion(c, info, opts, "mycmd", "mycmd -- --al", "txt")
	c.Assert(strings.Contains(out, "mycmd --alpha"), Equals, false, Commentf("zsh output:\n%s", out))

	out = getRuntimeCompletion(c, info, opts, "mycmd", "mycmd print b", "txt", "go")
	c.Assert(strings.Contains(out, "mycmd print b.go"), Equals, true, Commentf("zsh output:\n%s", out))

	argsInfo := usage.NewInfo("")
	argsInfo.AddCommand("read", "Read file", "file")

	out = getRuntimeCompletion(c, argsInfo, nil, "mycmd", "mycmd read a", "txt")
	c.Assert(strings.Contains(out, "mycmd read a.txt"), Equals, true, Commentf("zsh output:\n%s", out))
}

// getRuntimeCompletion runs zsh completion interactively using zpty and returns
// captured terminal output for given input keys
func getRuntimeCompletion(c *C, info *usage.Info, opts options.Map, name, keys string, fileExt ...string) string {
	if runtime.GOOS == "windows" {
		c.Skip("zsh runtime tests are not supported on Windows")
	}

	zshBin, err := exec.LookPath("zsh")
	if err != nil {
		c.Skip("zsh is not available: " + err.Error())
	}

	dir := c.MkDir()
	fpathDir := filepath.Join(dir, "fpath")

	c.Assert(os.Mkdir(fpathDir, 0755), IsNil)

	script := Generate(info, opts, name, fileExt...)
	compPath := filepath.Join(fpathDir, "_"+name)
	c.Assert(os.WriteFile(compPath, []byte(script), 0644), IsNil)

	c.Assert(os.WriteFile(filepath.Join(dir, "a.txt"), nil, 0644), IsNil)
	c.Assert(os.WriteFile(filepath.Join(dir, "b.go"), nil, 0644), IsNil)
	c.Assert(os.WriteFile(filepath.Join(dir, "c.TXT"), nil, 0644), IsNil)
	c.Assert(os.Mkdir(filepath.Join(dir, "sub"), 0755), IsNil)

	driverPath := filepath.Join(dir, "driver.zsh")
	c.Assert(os.WriteFile(driverPath, []byte(_ZSH_DRIVER), 0644), IsNil)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	args := []string{"-f", driverPath, name, fpathDir, filepath.Join(dir, "compdump"), keys}
	cmd := exec.CommandContext(ctx, zshBin, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "TERM=xterm")

	out, err := cmd.CombinedOutput()
	c.Assert(err, IsNil, Commentf("zsh output:\n%s", out))
	c.Assert(strings.Contains(string(out), "<<ERR>>"), Equals, false, Commentf("zsh output:\n%s", out))

	result := string(out)
	start := strings.Index(result, "<<OUT>>")
	end := strings.Index(result, "<<END>>")

	if start >= 0 && end > start {
		result = result[start+len("<<OUT>>") : end]
	}

	return result
}

func (s *ZSHSuite) TestOptionArgs(c *C) {
	info := usage.NewInfo("")

	info.AddOption("b:bool", "Bool option")
	info.AddOption("f:file", "File option", "file")
	info.AddOption("m:mode", "Mode option", "?mode")
	info.AddOption("M:mixed", "Mixed option")
	info.AddOption("S:string", "String option", "?value")

	opts := options.Map{
		"M:mixed":  {Type: options.MIXED},
		"S:string": {Type: options.STRING},
	}

	data := Generate(info, opts, "test")

	c.Assert(strings.Contains(data, `'(-b --bool)'{-b,--bool}'[Bool option]'`), Equals, true)
	c.Assert(strings.Contains(data, `'(-f --file)'{-f=,--file=}'[File option]:file:_files'`), Equals, true)
	c.Assert(strings.Contains(data, `'(-m --mode)'{-m=,--mode=}'[Mode option]::mode:_files'`), Equals, true)
	c.Assert(strings.Contains(data, `'(-M --mixed)'{-M=,--mixed=}'[Mixed option]:: :_files'`), Equals, true)
	c.Assert(strings.Contains(data, `'(-S --string)'{-S=,--string=}'[String option]::value:_files'`), Equals, true)

	c.Assert(isBoolOption(&usage.Option{Long: "bool"}, nil), Equals, true)
	c.Assert(isBoolOption(&usage.Option{Long: "file", Arg: "file"}, nil), Equals, false)
	c.Assert(isBoolOption(&usage.Option{Long: "bool"}, &options.V{Type: options.BOOL}), Equals, true)
	c.Assert(isBoolOption(&usage.Option{Long: "mixed", Arg: "?value"}, &options.V{Type: options.MIXED}), Equals, false)

	c.Assert(isOptionalOptionArg(&usage.Option{Long: "mode", Arg: "?mode"}, nil), Equals, true)
	c.Assert(isOptionalOptionArg(&usage.Option{Long: "mode", Arg: "mode"}, nil), Equals, false)
	c.Assert(isOptionalOptionArg(&usage.Option{Long: "mixed"}, &options.V{Type: options.MIXED}), Equals, true)
	c.Assert(isOptionalOptionArg(&usage.Option{Long: "string"}, &options.V{Type: options.STRING}), Equals, false)
}

func (s *ZSHSuite) TestCommandArgs(c *C) {
	info := usage.NewInfo("")

	info.AddCommand("add", "Add item", "file")
	info.AddCommand("list", "List items", "file")
	info.AddCommand("status", "Show status")

	info.AddOption("d:dir", "Directory")
	info.BoundOptions("list", "d:dir")

	opts := options.Map{"d:dir": {}}

	data := Generate(info, opts, "test", "txt")

	c.Assert(strings.Contains(data,
		"      'add')\n"+
			"        _arguments -S \\\n"+
			"          '1:file:_files -g \"*.(#i)txt\"' && ret=0\n"+
			"        ;;\n"),
		Equals, true)
	c.Assert(strings.Contains(data,
		"      'list')\n"+
			"        _arguments -S \\\n"+
			"          '(-d --dir)'{-d=,--dir=}'[Directory]: :_files -g \"*.(#i)txt\"' \\\n"+
			"          '1:file:_files -g \"*.(#i)txt\"' && ret=0\n"+
			"        ;;\n"),
		Equals, true)
	c.Assert(strings.Contains(data, "      *)"), Equals, false)

	info = usage.NewInfo("", "file")

	info.AddCommand("show", "Show item", "file")
	info.AddCommand("list", "List items")
	info.AddOption("d:dir", "Directory")
	info.BoundOptions("list", "d:dir")

	data = Generate(info, options.Map{"d:dir": {}}, "test", "txt")

	c.Assert(strings.Contains(data, "      'show')"), Equals, false)
	c.Assert(strings.Contains(data, "      *)"), Equals, true)

	info = usage.NewInfo("")
	info.AddCommand("add", "Add item", "file")

	data = Generate(info, nil, "test", "txt")

	c.Assert(strings.Contains(data,
		"      'add')\n"+
			"        _arguments -S \\\n"+
			"          '1:file:_files -g \"*.(#i)txt\"' && ret=0\n"+
			"        ;;\n"),
		Equals, true)
	c.Assert(strings.Contains(data, `    '*:: :->cmd_args'`), Equals, true)
}

func (s *ZSHSuite) TestArgsSpecs(c *C) {
	info := usage.NewInfo("", "arg1", "?arg2")
	c.Assert(genFilesSpec(info, ""), Equals, `'1:arg1:_files' '2::arg2:_files'`)

	info = usage.NewInfo("", "file…", "ignored")
	c.Assert(genFilesSpec(info, ""), Equals, `'*:file…:_files'`)

	info = usage.NewInfo("", "?files...")
	c.Assert(genFilesSpec(info, ""), Equals, `'*:files...:_files'`)

	info = usage.NewInfo("", "a:b")
	c.Assert(genFilesSpec(info, ""), Equals, `'1:a\:b:_files'`)

	info = usage.NewInfo("", "?")
	c.Assert(genFilesSpec(info, ""), Equals, `'1:: :_files'`)
}

func (s *ZSHSuite) TestAliases(c *C) {
	info := usage.NewInfo("")

	info.AddOption("h:help", "Show help")
	info.AddOption("o:output", "Output file", "file")
	info.AddOption("e:example", "Example option")

	opts := options.Map{
		"h:help":    {Type: options.BOOL, Alias: "u:usage about u:usage"},
		"o:output":  {Type: options.STRING, Alias: []string{"dest", ""}},
		"e:example": {Type: options.BOOL, Conflicts: "usage"},
	}

	data := Generate(info, opts, "test")

	c.Assert(strings.Contains(data,
		`'(-h --help -u --usage --about -e --example)'{-h,--help,-u,--usage,--about}'[Show help]'`),
		Equals, true)
	c.Assert(strings.Contains(data,
		`'(-o --output --dest)'{-o=,--output=,--dest=}'[Output file]:file:_files'`),
		Equals, true)
	c.Assert(strings.Contains(data,
		`'(-e --example --about -h --help -u --usage)'{-e,--example}'[Example option]'`),
		Equals, true)
}

func (s *ZSHSuite) TestConflicts(c *C) {
	c.Assert(getConflictMap(nil), HasLen, 0)

	conflicts := getConflictMap(options.Map{
		"a:alpha": {Conflicts: []string{"b:beta", "gamma"}},
		"b:beta":  {Conflicts: ""},
		"gamma":   {},
	})

	c.Assert(conflicts["alpha"], DeepEquals, []optionRef{
		{long: "beta", short: "b"},
		{long: "gamma"},
	})
	c.Assert(conflicts["beta"], DeepEquals, []optionRef{
		{long: "alpha", short: "a"},
	})
	c.Assert(conflicts["gamma"], DeepEquals, []optionRef{
		{long: "alpha", short: "a"},
	})

	c.Assert(getConflictMap(options.Map{"x:x": {Conflicts: 100}}), HasLen, 0)

	conflicts = getConflictMap(options.Map{
		"":        {Conflicts: "missing"},
		"a:alpha": {Conflicts: []string{"a:alpha", "b:beta", "b:beta", "missing"}},
		"b:beta":  nil,
	})

	c.Assert(conflicts["alpha"], DeepEquals, []optionRef{
		{long: "beta", short: "b"},
		{long: "missing"},
	})
	c.Assert(conflicts["beta"], DeepEquals, []optionRef{
		{long: "alpha", short: "a"},
	})
	c.Assert(conflicts["missing"], DeepEquals, []optionRef{
		{long: "alpha", short: "a"},
	})

	conflicts = getConflictMap(options.Map{
		"a:alpha": {Conflicts: "x:item10 y:item2"},
	})

	c.Assert(conflicts["alpha"], DeepEquals, []optionRef{
		{long: "item2", short: "y"},
		{long: "item10", short: "x"},
	})
}

func (s *ZSHSuite) TestEscaping(c *C) {
	c.Assert(sanitizeIdentifier("my-App.v1_x"), Equals, "my_App_v1_x")
	c.Assert(sanitizeCompdefName("my-app"), Equals, "my-app")
	c.Assert(sanitizeCompdefName("my\napp\t.cmd"), Equals, "my_app_.cmd")
	c.Assert(quoteZshString("abc"), Equals, "'abc'")
	c.Assert(quoteZshString("a'b"), Equals, `'a'\''b'`)
	c.Assert(escapeDoubleQuoted("a$b`c\"d\\e"), Equals, "a\\$b\\`c\\\"d\\\\e")
	c.Assert(cleanDescription("A {*b}bold{!}\nnext"), Equals, "A bold next")
	c.Assert(escapeSpecDescription(`Path [user's] \test`), Equals, `Path \[user's\] \\test`)
	c.Assert(escapeSpecArg("a:b"), Equals, `a\:b`)
	c.Assert(escapeDescribeName(`a:b\c`), Equals, `a\:b\\c`)
	c.Assert(genFilesAction(`a"$(id)`), Equals, `_files -g "a\"\$(id)"`)

	info := usage.NewInfo("", "files")

	info.AddCommand("clean", "Don't [clean]")
	info.AddOption("f:file", "User's [file]\npath", "path:name")
	info.BoundOptions("clean", "f:file")

	opts := options.Map{"f:file": {}}
	data := Generate(info, opts, "my-app.v1", "txt")

	c.Assert(strings.Contains(data, `_my_app_v1() {`), Equals, true)
	c.Assert(strings.Contains(data, `_my_app_v1 "$@"`), Equals, true)
	c.Assert(strings.Contains(data, `'(-f --file)'{-f=,--file=}'[User'\''s \[file\] path]:path\:name:_files -g "*.(#i)txt"'`), Equals, true)
	c.Assert(strings.Contains(data, `'clean')`), Equals, true)
	c.Assert(strings.Contains(data, `'clean:Don'\''t [clean]'`), Equals, true)

	data = Generate(usage.NewInfo(""), nil, "my\napp")
	c.Assert(strings.Contains(data, "#compdef my_app\n"), Equals, true)
	c.Assert(strings.Contains(data, "_my_app() {"), Equals, true)
	c.Assert(strings.Contains(data, "#compdef my\napp"), Equals, false)

	data = Generate(usage.NewInfo(""), nil, "test")
	c.Assert(strings.Contains(data, "  return ret\n}\n\n_test \"$@\"\n"), Equals, true)
	c.Assert(strings.Contains(data, "}\n\n\n"), Equals, false)
}

// ////////////////////////////////////////////////////////////////////////////////// //

func genTestOptionsWithString() options.Map {

	return options.Map{
		"a:option-aaa": {},
		"b:option-bbb": {Type: options.BOOL},
		"option-ccc":   {},
		"e:option-eee": {Conflicts: "d:option-ddd option-ccc"},
		"d:option-ddd": {Type: options.BOOL},
	}
}

func genTestOptionsWithSlice() options.Map {
	return options.Map{
		"a:option-aaa": {},
		"b:option-bbb": {Type: options.BOOL},
		"option-ccc":   {},
		"e:option-eee": {Conflicts: []string{"d:option-ddd", "option-ccc"}},
		"d:option-ddd": {Type: options.BOOL},
	}
}

func genTestUsageInfo() *usage.Info {
	info := usage.NewInfo("", "file…")

	info.AddCommand("print", "Print command")
	info.AddCommand("clean", "Clean command")

	info.AddOption("a:option-aaa", "Test option A")
	info.AddOption("b:option-bbb", "Test option B", "?bbb")
	info.AddOption("option-ccc", "Test option C", "file")

	info.AddOption("d:option-ddd", "Test option D")
	info.AddOption("e:option-eee", "Test option E")

	info.BoundOptions("clean", "d:option-ddd", "e:option-eee", "unknown")

	return info
}
