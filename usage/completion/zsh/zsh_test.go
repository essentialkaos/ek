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

typeset -A opt_args

_test() {
  _arguments \
    '(-a --option-aaa=)'{-a=,--option-aaa=}'[Test option A]: :_files -g "*.txt"' \
    '(-b --option-bbb)'{-b,--option-bbb}'[Test option B]' \
    '(--option-ccc=)'--option-ccc='[Test option C]:file:_files -g "*.txt"' \
    '1: :_test_cmds' \
    '*:: :->cmd_args' && ret=0

  case $state in
    cmd_args)
      case $words[1] in
        'clean')
          _arguments \
            '(-d --option-ddd)'{-d,--option-ddd}'[Test option D]' \
            '(-e --option-eee= -d --option-ddd --option-ccc)'{-e=,--option-eee=}'[Test option E]: :_files -g "*.txt"' \
        ;;
      esac
    ;;
  esac

  _files -g "*.txt"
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
	data := Generate(genTestUsageInfo(), genTestOptionsWithString(), "test", "*.txt")
	c.Assert(data, Equals, _RESULT)

	data = Generate(genTestUsageInfo(), genTestOptionsWithSlice(), "test", "*.txt")
	c.Assert(data, Equals, _RESULT)
}

func (s *ZSHSuite) TestAuxi(c *C) {
	info := usage.NewInfo("")

	c.Assert(genCommandsHandlers(info, nil, nil), Equals, "")
	c.Assert(genCommandsFunc(info), Equals, "")

	c.Assert(genFilesHandler(info, nil), Equals, "")

	info = usage.NewInfo("", "files")

	c.Assert(genFilesHandler(info, []string{"*.txt"}), Equals, "  _files -g \"*.txt\"")
	c.Assert(genFilesHandler(info, nil), Equals, "  _files")
}

func (s *ZSHSuite) TestCommandHandlers(c *C) {
	info := usage.NewInfo("")

	info.AddCommand("clean", "Clean command")
	info.AddCommand("run", "Run command")
	info.AddOption("d:dir", "Directory")

	info.BoundOptions("clean", "unknown")
	info.BoundOptions("run", "unknown")

	c.Assert(isCommandHandlersRequired(info), Equals, false)
	c.Assert(genCommandsHandlers(info, nil, nil), Equals, "")

	info.BoundOptions("clean", "d:dir", "d:dir", "unknown")

	c.Assert(isCommandHandlersRequired(info), Equals, true)
	c.Assert(genCommandsHandlers(info, nil, nil), Equals,
		"  case $state in\n"+
			"    cmd_args)\n"+
			"      case $words[1] in\n"+
			"        'clean')\n"+
			"          _arguments \\\n"+
			"            '(-d --dir=)'{-d=,--dir=}'[Directory]: :_files' \\\n"+
			"        ;;\n"+
			"      esac\n"+
			"    ;;\n"+
			"  esac\n")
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
	c.Assert(genFilesAction([]string{`a"$(id)`}), Equals, `_files -g "a\"\$(id)"`)

	info := usage.NewInfo("", "files")

	info.AddCommand("clean", "Don't [clean]")
	info.AddOption("f:file", "User's [file]\npath", "path:name")
	info.BoundOptions("clean", "f:file")

	opts := options.Map{"f:file": {}}
	data := Generate(info, opts, "my-app.v1", "*.txt")

	c.Assert(strings.Contains(data, `_my_app_v1() {`), Equals, true)
	c.Assert(strings.Contains(data, `_my_app_v1 "$@"`), Equals, true)
	c.Assert(strings.Contains(data, `'(-f --file=)'{-f=,--file=}'[User'\''s \[file\] path]:path\:name:_files -g "*.txt"'`), Equals, true)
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
