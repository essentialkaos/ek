package bash

// ////////////////////////////////////////////////////////////////////////////////// //
//                                                                                    //
//                         Copyright (c) 2026 ESSENTIAL KAOS                          //
//      Apache License, Version 2.0 <https://www.apache.org/licenses/LICENSE-2.0>     //
//                                                                                    //
// ////////////////////////////////////////////////////////////////////////////////// //

import (
	"testing"

	"github.com/essentialkaos/ek/v14/usage"

	. "github.com/essentialkaos/check"
)

// ////////////////////////////////////////////////////////////////////////////////// //

const _RESULT_FILES = `# Completion for test
# This completion is automatically generated

_test() {
  local cur cmds opts show_files cmd i

  COMPREPLY=()
  cur="${COMP_WORDS[COMP_CWORD]}"

  cmds="print clean"
  opts="--option-aaa --option-bbb --option-ccc"
  show_files="true"
  file_glob="[sr]pm"

  cmd=""
  for ((i=1; i<COMP_CWORD; i++)); do
    if [[ "${COMP_WORDS[i]}" != -* ]] ; then
      cmd="${COMP_WORDS[i]}"
      break
    fi
  done

  case $cmd in
    clean)
      opts="--option-ddd --option-eee"
      ;;

  esac

  if [[ $cur == -* ]] ; then
    COMPREPLY=($(compgen -W "$opts" -- "$cur"))
    return 0
  fi

  _test_filter "$cmds" "$opts" "$show_files" "$file_glob" "$cmd"
}

_test_filter() {
  local cmds="$1"
  local opts="$2"
  local show_files="$3"
  local file_glob="$4"
  local cmd="$5"

  local cmd1

  for cmd1 in $cmds ; do
    if [[ "$cmd1" == "$cmd" ]] ; then
      if [[ -z "$show_files" ]] ; then
        COMPREPLY=($(compgen -W "$opts" -- "$cur"))
      else
        _filedir "$file_glob"
      fi

      return 0
    fi
  done

  if [[ -n "$cmds" && -z "$cmd" ]] ; then
    COMPREPLY=($(compgen -W "$cmds" -- "$cur"))
    return 0
  fi

  if [[ -n "$show_files" ]] ; then
    _filedir "$file_glob"
  fi
}

complete -F _test test -o filenames
`

const _RESULT_NO_FILES = `# Completion for test
# This completion is automatically generated

_test() {
  local cur cmds opts show_files cmd i

  COMPREPLY=()
  cur="${COMP_WORDS[COMP_CWORD]}"

  cmds="print clean"
  opts="--option-aaa --option-bbb --option-ccc"
  show_files=""
  file_glob=""

  cmd=""
  for ((i=1; i<COMP_CWORD; i++)); do
    if [[ "${COMP_WORDS[i]}" != -* ]] ; then
      cmd="${COMP_WORDS[i]}"
      break
    fi
  done

  case $cmd in
    clean)
      opts="--option-ddd --option-eee"
      ;;

  esac

  if [[ $cur == -* ]] ; then
    COMPREPLY=($(compgen -W "$opts" -- "$cur"))
    return 0
  fi

  _test_filter "$cmds" "$opts" "$show_files" "$file_glob" "$cmd"
}

_test_filter() {
  local cmds="$1"
  local opts="$2"
  local show_files="$3"
  local file_glob="$4"
  local cmd="$5"

  local cmd1

  for cmd1 in $cmds ; do
    if [[ "$cmd1" == "$cmd" ]] ; then
      if [[ -z "$show_files" ]] ; then
        COMPREPLY=($(compgen -W "$opts" -- "$cur"))
      else
        _filedir "$file_glob"
      fi

      return 0
    fi
  done

  if [[ -n "$cmds" && -z "$cmd" ]] ; then
    COMPREPLY=($(compgen -W "$cmds" -- "$cur"))
    return 0
  fi

  if [[ -n "$show_files" ]] ; then
    _filedir "$file_glob"
  fi
}

complete -F _test test 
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
