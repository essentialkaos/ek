package bash

// ////////////////////////////////////////////////////////////////////////////////// //
//                                                                                    //
//                         Copyright (c) 2026 ESSENTIAL KAOS                          //
//      Apache License, Version 2.0 <https://www.apache.org/licenses/LICENSE-2.0>     //
//                                                                                    //
// ////////////////////////////////////////////////////////////////////////////////// //

import (
	"strings"
	"testing"

	"github.com/essentialkaos/ek/v14/usage"

	. "github.com/essentialkaos/check"
)

// ////////////////////////////////////////////////////////////////////////////////// //

const _RESULT_FILES = `# Completion for test
# This completion is automatically generated

_test() {
  local cur prev cmds opts arg_opts show_files file_glob cmd i opt prefix

  COMPREPLY=()
  cur="${COMP_WORDS[COMP_CWORD]}"
  prev="${COMP_WORDS[COMP_CWORD-1]}"

  cmds='print clean'
  opts='--option-aaa -a --option-bbb -b --option-ccc'
  arg_opts='--option-bbb -b'
  show_files="true"
  file_glob='[sr]pm'

  cmd=""
  for ((i=1; i<COMP_CWORD; i++)); do
    if [[ "${COMP_WORDS[i]}" == -* ]] ; then
      if [[ " $arg_opts " == *" ${COMP_WORDS[i]} "* ]] ; then
        i=$((i+1))
      fi
      continue
    fi

    cmd="${COMP_WORDS[i]}"
    break
  done

  case $cmd in
    'clean')
      opts='--option-ddd -d --option-eee -e'
      ;;

  esac

  if [[ $cur == -* && $cur == *=* ]] ; then
    opt="${cur%%=*}"
    if [[ " $arg_opts " == *" $opt "* ]] ; then
      prefix="${opt}="
      _test_filedir "${cur#*=}" "$file_glob"
      for ((i=0; i<${#COMPREPLY[@]}; i++)); do
        COMPREPLY[i]="${prefix}${COMPREPLY[i]}"
      done
      return 0
    fi
  fi

  if [[ " $arg_opts " == *" $prev "* ]] ; then
    _test_filedir "$cur" "$file_glob"
    return 0
  fi

  if [[ $cur == -* ]] ; then
    COMPREPLY=($(compgen -W "$opts" -- "$cur"))
    return 0
  fi

  _test_filter "$cmds" "$opts" "$show_files" "$file_glob" "$cmd" "$cur"
}

_test_filter() {
  local cmds="$1"
  local opts="$2"
  local show_files="$3"
  local file_glob="$4"
  local cmd="$5"
  local cur="$6"

  if [[ -n "$cmd" && " $cmds " == *" $cmd "* ]] ; then
    if [[ -z "$show_files" ]] ; then
      COMPREPLY=($(compgen -W "$opts" -- "$cur"))
    else
      _test_filedir "$cur" "$file_glob"
    fi

    return 0
  fi

  if [[ -n "$cmds" && -z "$cmd" ]] ; then
    COMPREPLY=($(compgen -W "$cmds" -- "$cur"))
    return 0
  fi

  if [[ -n "$show_files" ]] ; then
    _test_filedir "$cur" "$file_glob"
  fi
}

_test_filedir() {
  local value="$1"
  local file_glob="$2"
  local file

  if [[ -n "$file_glob" ]] ; then
    while IFS= read -r file ; do
      COMPREPLY+=("$file")
    done < <(compgen -f -X "!*.${file_glob}" -- "$value")

    while IFS= read -r file ; do
      COMPREPLY+=("$file")
    done < <(compgen -d -- "$value")
  else
    while IFS= read -r file ; do
      COMPREPLY+=("$file")
    done < <(compgen -f -- "$value")
  fi
}

complete -F _test 'test' -o filenames
`

const _RESULT_NO_FILES = `# Completion for test
# This completion is automatically generated

_test() {
  local cur prev cmds opts arg_opts show_files file_glob cmd i opt prefix

  COMPREPLY=()
  cur="${COMP_WORDS[COMP_CWORD]}"
  prev="${COMP_WORDS[COMP_CWORD-1]}"

  cmds='print clean'
  opts='--option-aaa -a --option-bbb -b --option-ccc'
  arg_opts='--option-bbb -b'
  show_files=""
  file_glob=''

  cmd=""
  for ((i=1; i<COMP_CWORD; i++)); do
    if [[ "${COMP_WORDS[i]}" == -* ]] ; then
      if [[ " $arg_opts " == *" ${COMP_WORDS[i]} "* ]] ; then
        i=$((i+1))
      fi
      continue
    fi

    cmd="${COMP_WORDS[i]}"
    break
  done

  case $cmd in
    'clean')
      opts='--option-ddd -d --option-eee -e'
      ;;

  esac

  if [[ $cur == -* && $cur == *=* ]] ; then
    opt="${cur%%=*}"
    if [[ " $arg_opts " == *" $opt "* ]] ; then
      prefix="${opt}="
      _test_filedir "${cur#*=}" "$file_glob"
      for ((i=0; i<${#COMPREPLY[@]}; i++)); do
        COMPREPLY[i]="${prefix}${COMPREPLY[i]}"
      done
      return 0
    fi
  fi

  if [[ " $arg_opts " == *" $prev "* ]] ; then
    _test_filedir "$cur" "$file_glob"
    return 0
  fi

  if [[ $cur == -* ]] ; then
    COMPREPLY=($(compgen -W "$opts" -- "$cur"))
    return 0
  fi

  _test_filter "$cmds" "$opts" "$show_files" "$file_glob" "$cmd" "$cur"
}

_test_filter() {
  local cmds="$1"
  local opts="$2"
  local show_files="$3"
  local file_glob="$4"
  local cmd="$5"
  local cur="$6"

  if [[ -n "$cmd" && " $cmds " == *" $cmd "* ]] ; then
    if [[ -z "$show_files" ]] ; then
      COMPREPLY=($(compgen -W "$opts" -- "$cur"))
    else
      _test_filedir "$cur" "$file_glob"
    fi

    return 0
  fi

  if [[ -n "$cmds" && -z "$cmd" ]] ; then
    COMPREPLY=($(compgen -W "$cmds" -- "$cur"))
    return 0
  fi

  if [[ -n "$show_files" ]] ; then
    _test_filedir "$cur" "$file_glob"
  fi
}

_test_filedir() {
  local value="$1"
  local file_glob="$2"
  local file

  if [[ -n "$file_glob" ]] ; then
    while IFS= read -r file ; do
      COMPREPLY+=("$file")
    done < <(compgen -f -X "!*.${file_glob}" -- "$value")

    while IFS= read -r file ; do
      COMPREPLY+=("$file")
    done < <(compgen -d -- "$value")
  else
    while IFS= read -r file ; do
      COMPREPLY+=("$file")
    done < <(compgen -f -- "$value")
  fi
}

complete -F _test 'test' -o filenames
`

// ////////////////////////////////////////////////////////////////////////////////// //

func Test(t *testing.T) { TestingT(t) }

type BashSuite struct{}

// ////////////////////////////////////////////////////////////////////////////////// //

var _ = Suite(&BashSuite{})

// ////////////////////////////////////////////////////////////////////////////////// //

func (s *BashSuite) TestGenerator(c *C) {
	completion := Generate(genTestUsageInfo(true), "test", "[sr]pm")
	c.Assert(completion, Equals, _RESULT_FILES)

	completion = Generate(genTestUsageInfo(false), "test")
	c.Assert(completion, Equals, _RESULT_NO_FILES)
}

func (s *BashSuite) TestAuxi(c *C) {
	info := usage.NewInfo("")

	c.Assert(isCommandHandlersRequired(info), Equals, false)
	c.Assert(genCommandsHandlers(info), Equals, "")
	c.Assert(hasOptionsWithArgs(info), Equals, false)
	c.Assert(genOptionsWithArgsList(info), Equals, "")

	info.AddOption("d:dir", "Directory", "path")

	c.Assert(hasOptionsWithArgs(info), Equals, true)
	c.Assert(genOptionsWithArgsList(info), Equals, "--dir -d")
	c.Assert(getOptionTokens(&usage.Option{Long: "dir", Short: "d"}), DeepEquals, []string{"--dir", "-d"})
	c.Assert(getOptionTokens(&usage.Option{Long: "dir"}), DeepEquals, []string{"--dir"})
}

func (s *BashSuite) TestCommandHandlers(c *C) {
	info := usage.NewInfo("")

	info.AddCommand("clean", "Clean command")
	info.AddCommand("run", "Run command")
	info.BoundOptions("clean", "unknown")

	c.Assert(isCommandHandlersRequired(info), Equals, false)
	c.Assert(genCommandsHandlers(info), Equals, "")

	info.AddOption("d:dir", "Directory", "path")
	info.BoundOptions("run", "d:dir", "d:dir", "unknown")

	c.Assert(isCommandHandlersRequired(info), Equals, true)
	c.Assert(genCommandsHandlers(info), Equals,
		"  case $cmd in\n    'run')\n      opts='--dir -d'\n      ;;\n\n  esac")
}

func (s *BashSuite) TestShellQuoting(c *C) {
	c.Assert(quoteShellString("abc"), Equals, "'abc'")
	c.Assert(quoteShellString(""), Equals, "''")
	c.Assert(quoteShellString("a'b"), Equals, `'a'\''b'`)
	c.Assert(quoteShellString("app$(id)"), Equals, "'app$(id)'")

	c.Assert(sanitizeIdentifier("my-app.v1"), Equals, "my_app_v1")
	c.Assert(sanitizeIdentifier("app$(x)"), Equals, "app__x_")
	c.Assert(sanitizeComment("app\nrm -rf\r"), Equals, "app rm -rf ")
}

func (s *BashSuite) TestUnsafeValues(c *C) {
	info := usage.NewInfo("")

	info.AddCommand("run'me", "Run command")
	info.AddOption("o:out$(x)", "Output", "path")

	completion := Generate(info, "my-app$(id)", "txt")

	c.Assert(strings.Contains(completion, "complete -F _my_app__id_ 'my-app$(id)'"), Equals, true)
	c.Assert(strings.Contains(completion, `cmds='run'\''me'`), Equals, true)
	c.Assert(strings.Contains(completion, `opts='--out$(x) -o'`), Equals, true)
	c.Assert(strings.Contains(completion, `arg_opts='--out$(x) -o'`), Equals, true)
	c.Assert(strings.Contains(completion, "file_glob='txt'"), Equals, true)
}

// ////////////////////////////////////////////////////////////////////////////////// //

func genTestUsageInfo(withFiles bool) *usage.Info {
	var info *usage.Info

	if withFiles {
		info = usage.NewInfo("", "spec-file")
	} else {
		info = usage.NewInfo("")
	}

	info.AddCommand("print", "Print command")
	info.AddCommand("clean", "Clean command")

	info.AddOption("a:option-aaa", "Test option A")
	info.AddOption("b:option-bbb", "Test option B", "?bbb")
	info.AddOption("option-ccc", "Test option C")

	info.AddOption("d:option-ddd", "Test option D")
	info.AddOption("e:option-eee", "Test option E")

	info.BoundOptions("clean", "d:option-ddd", "e:option-eee", "unknown")

	return info
}
