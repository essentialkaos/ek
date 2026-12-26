package zsh

// ////////////////////////////////////////////////////////////////////////////////// //
//                                                                                    //
//                         Copyright (c) 2026 ESSENTIAL KAOS                          //
//      Apache License, Version 2.0 <https://www.apache.org/licenses/LICENSE-2.0>     //
//                                                                                    //
// ////////////////////////////////////////////////////////////////////////////////// //

import (
	"strings"
	"testing"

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
    '(-a --option-aaa)'{-a=,--option-aaa=}'[Test option A]: :_files -g "*.txt"' \
    '(-b --option-bbb)'{-b,--option-bbb}'[Test option B]' \
    '(--option-ccc -e --option-eee)'--option-ccc='[Test option C]:file:_files -g "*.txt"' \
    '1: :_test_cmds' \
    '*:: :->cmd_args' && ret=0

  if [[ $state == cmd_args ]]; then
    case $words[1] in
      'clean')
        _arguments -S \
          '(-d --option-ddd -e --option-eee)'{-d,--option-ddd}'[Test option D]' \
          '(-e --option-eee --option-ccc -d --option-ddd)'{-e=,--option-eee=}'[Test option E]: :_files -g "*.txt"' \
          '*: :_files -g "*.txt"' && ret=0
        ;;
      *)
        _arguments -S \
          '*: :_files -g "*.txt"' && ret=0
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
	c.Assert(buildFileGlob([]string{"txt"}), Equals, "*.txt")
	c.Assert(buildFileGlob([]string{"txt", "", "md"}), Equals, "*.(txt|md)")

	c.Assert(genFilesSpec(info, ""), Equals, "")
	c.Assert(genFilesSpec(info, "*.txt"), Equals, "")
	c.Assert(strings.Contains(Generate(info, nil, "test"), `    '*: :' && ret=0`), Equals, true)

	info = usage.NewInfo("", "files")

	c.Assert(genFilesSpec(info, "*.txt"), Equals, `'*: :_files -g "*.txt"'`)
	c.Assert(genFilesSpec(info, ""), Equals, `'*: :_files'`)

	data := Generate(info, nil, "test", "txt")
	c.Assert(strings.Contains(data, `    '*: :_files -g "*.txt"' && ret=0`), Equals, true)

	data = Generate(info, nil, "test", "txt", "md")
	c.Assert(strings.Contains(data, `    '*: :_files -g "*.(txt|md)"' && ret=0`), Equals, true)

	info.AddCommand("clean", "Clean command")
	data = Generate(info, nil, "test", "txt")

	c.Assert(strings.Contains(data, `    '1: :_test_cmds' \`), Equals, true)
	c.Assert(strings.Contains(data, `    '*: :_files -g "*.txt"' && ret=0`), Equals, true)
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
	c.Assert(strings.Contains(data, `'(-f --file)'{-f=,--file=}'[User'\''s \[file\] path]:path\:name:_files -g "*.txt"'`), Equals, true)
	c.Assert(strings.Contains(data, `'clean')`), Equals, true)
	c.Assert(strings.Contains(data, `'clean:Don'\''t [clean]'`), Equals, true)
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
