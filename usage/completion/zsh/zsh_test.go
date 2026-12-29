package zsh

// ////////////////////////////////////////////////////////////////////////////////// //
//                                                                                    //
//                         Copyright (c) 2026 ESSENTIAL KAOS                          //
//      Apache License, Version 2.0 <https://www.apache.org/licenses/LICENSE-2.0>     //
//                                                                                    //
// ////////////////////////////////////////////////////////////////////////////////// //

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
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
zpty -w z "PROMPT='<<''P>> '; RPROMPT=''; fpath=($fpathdir \$fpath); autoload -Uz compinit; compinit -u -d $dumpfile; ${cmdname}() { :; }; compdef _${cmdname} ${cmdname}; bindkey -e"$'\n'

wait_prompt() {
  local deadline=$((SECONDS + 8)) chunk acc=""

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
deadline=$((SECONDS + 8))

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

  if (( idle >= 8 )); then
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
	c.Assert(buildFileGlob([]string{"*.txt"}), Equals, "*.txt")
	c.Assert(buildFileGlob([]string{"*.txt", "*.go"}), Equals, "(*.txt|*.go)")
	c.Assert(buildFileGlob([]string{"txt", "*.go"}), Equals, "(*.(#i)txt|*.go)")
	c.Assert(buildFileGlob([]string{"dir/*.go"}), Equals, "dir/*.go")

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
	c.Assert(strings.Contains(data, `    '*:: :->cmd_args' && ret=0`), Equals, true)
	c.Assert(strings.Contains(data,
		"      *)\n"+
			"        _arguments -S \\\n"+
			"          '1:files:_files -g \"*.(#i)txt\"' && ret=0\n"+
			"        ;;\n"),
		Equals, true)
	c.Assert(strings.Contains(data, "\n    '1:files:"), Equals, false)
}

func (s *ZSHSuite) TestCommandHandlers(c *C) {
	info := usage.NewInfo("")

	info.AddCommand("clean", "Clean command")
	info.AddCommand("run", "Run command")
	info.AddOption("d:dir", "Directory", "dir")

	info.BoundOptions("clean", "unknown")
	info.BoundOptions("run", "unknown")

	c.Assert(isCommandHandlersRequired(info, nil), Equals, false)
	c.Assert(genCommandsHandlers(info, nil, ""), Equals, "")

	info.BoundOptions("clean", "d:dir", "d:dir", "unknown")

	c.Assert(isCommandHandlersRequired(info, nil), Equals, true)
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
	if runtime.GOOS == "windows" {
		c.Skip("zsh runtime tests are not supported on Windows")
	}

	zshBin, err := exec.LookPath("zsh")
	if err != nil {
		c.Skip("zsh is not available: " + err.Error())
	}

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

	argsInfo := usage.NewInfo("")
	argsInfo.AddCommand("read", "Read file", "file")

	globalArgsInfo := usage.NewInfo("", "file")
	globalArgsInfo.AddCommand("clean", "Clean command")

	cases := []runtimeCase{
		{info: info, opts: opts, keys: "mycmd cl", fileExt: []string{"txt"}, contains: "mycmd clean"},
		{info: info, opts: opts, keys: "mycmd --al", fileExt: []string{"txt"}, contains: "mycmd --alpha"},
		{info: info, opts: opts, keys: "mycmd --ex", fileExt: []string{"txt"}, contains: "mycmd --extra"},
		{info: info, opts: opts, keys: "mycmd print a", fileExt: []string{"txt"}, contains: "mycmd print a.txt"},
		{info: info, opts: opts, keys: "mycmd print c", fileExt: []string{"txt"}, contains: "mycmd print c.TXT"},
		{info: info, opts: opts, keys: "mycmd --dir a", fileExt: []string{"txt"}, contains: "mycmd --dir a.txt"},
		{info: info, opts: opts, keys: "mycmd clean --ga", fileExt: []string{"txt"}, contains: "mycmd clean --gamma"},
		{info: info, opts: opts, keys: "mycmd --mo", fileExt: []string{"txt"}, contains: "mycmd --mode"},
		{info: info, opts: opts, keys: "mycmd --qu", fileExt: []string{"txt"}, contains: "mycmd --quote"},
		{info: info, opts: opts, keys: "mycmd -- --al", fileExt: []string{"txt"}, notContains: "mycmd --alpha"},
		{info: info, opts: opts, keys: "mycmd print b", fileExt: []string{"txt", "go"}, contains: "mycmd print b.go"},
		{info: argsInfo, keys: "mycmd read a", fileExt: []string{"txt"}, contains: "mycmd read a.txt"},
		{info: globalArgsInfo, keys: "mycmd cl", fileExt: []string{"txt"}, contains: "mycmd clean"},
		{info: globalArgsInfo, keys: "mycmd clean a", fileExt: []string{"txt"}, contains: "mycmd clean a.txt"},
	}

	results := make([]runtimeResult, len(cases))
	semaphore := make(chan struct{}, 4)

	var wg sync.WaitGroup

	for i, tc := range cases {
		wg.Add(1)

		go func(index int, testCase runtimeCase) {
			defer wg.Done()

			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			out, err := runRuntimeCompletion(zshBin, testCase, "mycmd")
			results[index] = runtimeResult{out: out, err: err}
		}(i, tc)
	}

	wg.Wait()

	for i, tc := range cases {
		result := results[i]

		c.Assert(result.err, IsNil, Commentf("zsh %s error: %s", tc.keys, result.err))

		if tc.contains != "" {
			c.Assert(strings.Contains(result.out, tc.contains), Equals, true, Commentf("zsh output for %q: %s", tc.keys, result.out))
		}

		if tc.notContains != "" {
			c.Assert(strings.Contains(result.out, tc.notContains), Equals, false, Commentf("zsh output for %q: %s", tc.keys, result.out))
		}
	}
}

// runtimeCase describes single runtime completion test case
type runtimeCase struct {
	info        *usage.Info
	opts        options.Map
	keys        string
	fileExt     []string
	contains    string
	notContains string
}

// runtimeResult holds output and error of runtime completion test case
type runtimeResult struct {
	out string
	err error
}

// runRuntimeCompletion runs zsh completion interactively using zpty and returns
// captured terminal output for given test case
func runRuntimeCompletion(zshBin string, testCase runtimeCase, name string) (string, error) {
	dir, err := os.MkdirTemp("", "ek-zsh-runtime-*")
	if err != nil {
		return "", err
	}

	defer os.RemoveAll(dir)

	fpathDir := filepath.Join(dir, "fpath")

	err = os.Mkdir(fpathDir, 0755)
	if err != nil {
		return "", err
	}

	script := Generate(testCase.info, testCase.opts, name, testCase.fileExt...)
	err = os.WriteFile(filepath.Join(fpathDir, "_"+name), []byte(script), 0644)
	if err != nil {
		return "", err
	}

	for _, fileName := range []string{"a.txt", "b.go", "c.TXT"} {
		err = os.WriteFile(filepath.Join(dir, fileName), nil, 0644)
		if err != nil {
			return "", err
		}
	}

	err = os.Mkdir(filepath.Join(dir, "sub"), 0755)
	if err != nil {
		return "", err
	}

	driverPath := filepath.Join(dir, "driver.zsh")
	err = os.WriteFile(driverPath, []byte(_ZSH_DRIVER), 0644)
	if err != nil {
		return "", err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	args := []string{"-f", driverPath, name, fpathDir, filepath.Join(dir, "compdump"), testCase.keys}
	cmd := exec.CommandContext(ctx, zshBin, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "TERM=xterm")

	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("%w\n%s", err, out)
	}

	result := string(out)

	if strings.Contains(result, "<<ERR>>") {
		return "", fmt.Errorf("zsh driver error:\n%s", result)
	}

	if errLine := findRuntimeError(result); errLine != "" {
		return "", fmt.Errorf("zsh completion error: %s", errLine)
	}

	start := strings.Index(result, "<<OUT>>")
	end := strings.Index(result, "<<END>>")

	if start >= 0 && end > start {
		result = result[start+len("<<OUT>>") : end]
	}

	return result, nil
}

// findRuntimeError returns first zsh completion error line from output
func findRuntimeError(result string) string {
	for _, line := range strings.Split(result, "\n") {
		if strings.HasPrefix(line, "_arguments:") || strings.HasPrefix(line, "_describe:") {
			return line
		}
	}

	return ""
}

func (s *ZSHSuite) TestRuntimeErrorDetection(c *C) {
	c.Assert(findRuntimeError("normal output"), Equals, "")
	c.Assert(findRuntimeError("foo\n_arguments:comparguments:325: doubled argument definition: 1:files\nbar"),
		Equals, "_arguments:comparguments:325: doubled argument definition: 1:files")
	c.Assert(findRuntimeError("_describe:bad description"), Equals, "_describe:bad description")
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

	opts = options.Map{
		"bool": {Type: options.BOOL, Alias: "x:extra"},
	}

	data = Generate(info, opts, "test")

	c.Assert(strings.Contains(data, `{-b,--bool,-x,--extra}'[Bool option]'`), Equals, true)
	c.Assert(strings.Contains(data, `--bool=`), Equals, false)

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

	c.Assert(strings.Contains(data, "      'show')"), Equals, true)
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

func (s *ZSHSuite) TestBoundOptionAliases(c *C) {
	info := usage.NewInfo("")

	info.AddOption("a:alpha", "Alpha")
	info.AddCommand("run", "Run")
	info.BoundOptions("run", "d:dest")

	opts := options.Map{"a:alpha": {Type: options.BOOL, Alias: "d:dest"}}

	c.Assert(isCommandHandlersRequired(info, opts), Equals, true)

	data := Generate(info, opts, "test")

	c.Assert(strings.Contains(data, "\n    '(-a --alpha -d --dest)'"), Equals, false)
	c.Assert(strings.Contains(data,
		"          '(-a --alpha -d --dest)'{-a,--alpha,-d,--dest}'[Alpha]' && ret=0\n"),
		Equals, true)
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

	info.AddOption("s:size", "Size", "size")

	opts["s:size"] = &options.V{Type: options.STRING, Alias: "z:size"}

	data = Generate(info, opts, "test")

	c.Assert(strings.Contains(data,
		`'(-s --size -z)'{-s=,--size=,-z=}'[Size]:size:_files'`),
		Equals, true)
}

func (s *ZSHSuite) TestConflicts(c *C) {
	c.Assert(getConflictMap(nil), HasLen, 0)
	c.Assert(dedupeOptionRefs([]optionRef{
		{long: "size", short: "s"},
		{long: "size", short: "s"},
		{long: "size", short: "z"},
	}), DeepEquals, []optionRef{
		{long: "size", short: "s"},
		{long: "size", short: "z"},
	})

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

	conflicts = getConflictMap(options.Map{
		"a:alpha": {Alias: "x:extra", Conflicts: "a:alpha b:beta"},
		"b:beta":  {},
	})

	c.Assert(conflicts["alpha"], DeepEquals, []optionRef{
		{long: "beta", short: "b"},
	})
	c.Assert(conflicts["beta"], DeepEquals, []optionRef{
		{long: "alpha", short: "a"},
		{long: "extra", short: "x"},
	})

	conflicts = getConflictMap(options.Map{
		"a:alpha": {Conflicts: "s:size"},
		"s:size":  {Alias: "z:size"},
	})

	c.Assert(conflicts["alpha"], DeepEquals, []optionRef{
		{long: "size", short: "s"},
		{long: "size", short: "z"},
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
	c.Assert(escapeSpecArg(`a\:b`), Equals, `a\\\:b`)
	c.Assert(escapeDescribeName(`a:b\c`), Equals, `a\:b\\c`)
	c.Assert(escapeDescribeDescription(`Path C:\temp`), Equals, `Path C:\\temp`)
	c.Assert(genFilesAction(`a"$(id)`), Equals, `_files -g "a\"\$(id)"`)

	info := usage.NewInfo("", "files")

	info.AddCommand("clean", "Don't [clean]")
	info.AddCommand("copy", `Path C:\temp`)
	info.AddOption("f:file", "User's [file]\npath", "path:name")
	info.BoundOptions("clean", "f:file")

	opts := options.Map{"f:file": {}}
	data := Generate(info, opts, "my-app.v1", "txt")

	c.Assert(strings.Contains(data, `_my_app_v1() {`), Equals, true)
	c.Assert(strings.Contains(data, `_my_app_v1 "$@"`), Equals, true)
	c.Assert(strings.Contains(data, `'(-f --file)'{-f=,--file=}'[User'\''s \[file\] path]:path\:name:_files -g "*.(#i)txt"'`), Equals, true)
	c.Assert(strings.Contains(data, `'clean')`), Equals, true)
	c.Assert(strings.Contains(data, `'clean:Don'\''t [clean]'`), Equals, true)
	c.Assert(strings.Contains(data, `'copy:Path C:\\temp'`), Equals, true)

	data = Generate(usage.NewInfo(""), nil, "my\napp")
	c.Assert(strings.Contains(data, "#compdef my_app\n"), Equals, true)
	c.Assert(strings.Contains(data, "_my_app() {"), Equals, true)
	c.Assert(strings.Contains(data, "#compdef my\napp"), Equals, false)

	data = Generate(usage.NewInfo(""), nil, "test")
	c.Assert(strings.Contains(data, "  return ret\n}\n\n_test \"$@\"\n"), Equals, true)
	c.Assert(strings.Contains(data, "}\n\n\n"), Equals, false)

	info = usage.NewInfo("")
	info.AddOption("p:$(touch /tmp/pwn)", "Bad option")
	info.AddOption("b:bad;option", "Bad option 2")
	info.AddOption("a:alpha", "Good option")
	info.AddOption("e:extra", "Good option 2")

	opts = options.Map{
		"a:alpha": {Alias: "y:$(x) z:good-alias"},
		"e:extra": {Conflicts: "b:bad;option"},
	}

	data = Generate(info, opts, "test")

	c.Assert(strings.Contains(data, "touch"), Equals, false)
	c.Assert(strings.Contains(data, "$("), Equals, false)
	c.Assert(strings.Contains(data, "bad;option"), Equals, false)
	c.Assert(strings.Contains(data, "--good-alias"), Equals, true)
	c.Assert(strings.Contains(data, "--alpha"), Equals, true)
	c.Assert(strings.Contains(data, "--extra"), Equals, true)

	info = usage.NewInfo("", `path\:$(touch /tmp/pwn)`)
	info.AddOption("c:colon", "Colon option", `a\:$(touch /tmp/pwn)`)

	data = Generate(info, nil, "test")

	c.Assert(strings.Contains(data, `path\\\:$(touch /tmp/pwn)`), Equals, true)
	c.Assert(strings.Contains(data, `a\\\:$(touch /tmp/pwn)`), Equals, true)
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
