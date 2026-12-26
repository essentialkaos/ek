package bash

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

const _RESULT_FILES = `# Completion for test
# This completion is automatically generated

_test() {
  local cur prev cmds opts arg_opts opt_arg_opts show_files file_glob end_opts cmd i opt prefix

  COMPREPLY=()
  cur="${COMP_WORDS[COMP_CWORD]}"
  prev="${COMP_WORDS[COMP_CWORD-1]}"

  cmds='print clean'
  opts='--option-aaa -a --option-bbb -b --option-ccc'
  arg_opts='--option-bbb -b'
  opt_arg_opts=''
  show_files="true"
  file_glob='[sr]pm'

  cmd=""
  end_opts=""
  for ((i=1; i<COMP_CWORD; i++)); do
    if [[ "${COMP_WORDS[i]}" == "--" && -z "$end_opts" ]] ; then
      end_opts="true"
      continue
    fi

    if [[ -z "$end_opts" && "${COMP_WORDS[i]}" == -* ]] ; then
      if [[ " $arg_opts " == *" ${COMP_WORDS[i]} "* ]] ; then
        i=$((i+1))
      fi
      continue
    fi

    if [[ -z "$cmd" && "${COMP_WORDS[i]}" != -* ]] ; then
      cmd="${COMP_WORDS[i]}"
    fi
  done

  case $cmd in
    'clean')
      opts='--option-ddd -d --option-eee -e'
      ;;

  esac

  if [[ -z "$end_opts" ]] ; then
    if [[ $cur == -* && $cur == *=* ]] ; then
      opt="${cur%%=*}"
      if [[ " $arg_opts $opt_arg_opts " == *" $opt "* ]] ; then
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
  fi

  _test_filter "$cmds" "$opts" "$show_files" "$file_glob" "$cmd" "$cur" "$end_opts"
}

_test_filter() {
  local cmds="$1"
  local opts="$2"
  local show_files="$3"
  local file_glob="$4"
  local cmd="$5"
  local cur="$6"
  local end_opts="$7"

  if [[ -n "$cmd" && " $cmds " == *" $cmd "* ]] ; then
    if [[ -z "$show_files" ]] ; then
      if [[ -z "$end_opts" ]] ; then
        COMPREPLY=($(compgen -W "$opts" -- "$cur"))
      fi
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
  local file nocasematch_set extglob_set

  if [[ -n "$file_glob" ]] ; then
    nocasematch_set=""
    if shopt -q nocasematch ; then
      nocasematch_set="true"
    fi

    extglob_set=""
    if shopt -q extglob ; then
      extglob_set="true"
    fi

    shopt -s nocasematch extglob

    while IFS= read -r file ; do
      COMPREPLY+=("$file")
    done < <(compgen -f -X "!*.${file_glob}" -- "$value")

    if [[ -z "$nocasematch_set" ]] ; then
      shopt -u nocasematch
    fi

    if [[ -z "$extglob_set" ]] ; then
      shopt -u extglob
    fi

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
  local cur prev cmds opts arg_opts opt_arg_opts show_files file_glob end_opts cmd i opt prefix

  COMPREPLY=()
  cur="${COMP_WORDS[COMP_CWORD]}"
  prev="${COMP_WORDS[COMP_CWORD-1]}"

  cmds='print clean'
  opts='--option-aaa -a --option-bbb -b --option-ccc'
  arg_opts='--option-bbb -b'
  opt_arg_opts=''
  show_files=""
  file_glob=''

  cmd=""
  end_opts=""
  for ((i=1; i<COMP_CWORD; i++)); do
    if [[ "${COMP_WORDS[i]}" == "--" && -z "$end_opts" ]] ; then
      end_opts="true"
      continue
    fi

    if [[ -z "$end_opts" && "${COMP_WORDS[i]}" == -* ]] ; then
      if [[ " $arg_opts " == *" ${COMP_WORDS[i]} "* ]] ; then
        i=$((i+1))
      fi
      continue
    fi

    if [[ -z "$cmd" && "${COMP_WORDS[i]}" != -* ]] ; then
      cmd="${COMP_WORDS[i]}"
    fi
  done

  case $cmd in
    'clean')
      opts='--option-ddd -d --option-eee -e'
      ;;

  esac

  if [[ -z "$end_opts" ]] ; then
    if [[ $cur == -* && $cur == *=* ]] ; then
      opt="${cur%%=*}"
      if [[ " $arg_opts $opt_arg_opts " == *" $opt "* ]] ; then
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
  fi

  _test_filter "$cmds" "$opts" "$show_files" "$file_glob" "$cmd" "$cur" "$end_opts"
}

_test_filter() {
  local cmds="$1"
  local opts="$2"
  local show_files="$3"
  local file_glob="$4"
  local cmd="$5"
  local cur="$6"
  local end_opts="$7"

  if [[ -n "$cmd" && " $cmds " == *" $cmd "* ]] ; then
    if [[ -z "$show_files" ]] ; then
      if [[ -z "$end_opts" ]] ; then
        COMPREPLY=($(compgen -W "$opts" -- "$cur"))
      fi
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
  local file nocasematch_set extglob_set

  if [[ -n "$file_glob" ]] ; then
    nocasematch_set=""
    if shopt -q nocasematch ; then
      nocasematch_set="true"
    fi

    extglob_set=""
    if shopt -q extglob ; then
      extglob_set="true"
    fi

    shopt -s nocasematch extglob

    while IFS= read -r file ; do
      COMPREPLY+=("$file")
    done < <(compgen -f -X "!*.${file_glob}" -- "$value")

    if [[ -z "$nocasematch_set" ]] ; then
      shopt -u nocasematch
    fi

    if [[ -z "$extglob_set" ]] ; then
      shopt -u extglob
    fi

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

	completion = Generate(genTestUsageInfo(true), "test", "txt", "go")
	c.Assert(strings.Contains(completion, "file_glob='@(txt|go)'"), Equals, true)
}

func (s *BashSuite) TestAuxi(c *C) {
	info := usage.NewInfo("")

	c.Assert(isCommandHandlersRequired(info), Equals, false)
	c.Assert(genCommandsHandlers(info), Equals, "")
	c.Assert(hasOptionsWithArgs(info), Equals, false)
	c.Assert(genOptionsWithArgsList(info), Equals, "")
	c.Assert(buildFileExt(nil), Equals, "")
	c.Assert(buildFileExt([]string{""}), Equals, "")
	c.Assert(buildFileExt([]string{"txt"}), Equals, "txt")
	c.Assert(buildFileExt([]string{"txt", "", "go"}), Equals, "@(txt|go)")

	info.AddOption("d:dir", "Directory", "path")
	info.AddOption("m:mode", "Mode", "?mode")

	c.Assert(hasOptionsWithArgs(info), Equals, true)
	c.Assert(genOptionsWithArgsList(info), Equals, "--dir -d")
	c.Assert(genOptionalOptionsWithArgsList(info), Equals, "--mode -m")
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

func (s *BashSuite) TestRuntimeCommands(c *C) {
	c.Assert(getCompletion(c, genTestUsageInfo(true), []string{"test", ""}), DeepEquals,
		[]string{"clean", "print"})
	c.Assert(getCompletion(c, genTestUsageInfo(true), []string{"test", "pri"}), DeepEquals,
		[]string{"print"})
}

func (s *BashSuite) TestRuntimeOptions(c *C) {
	info := genTestUsageInfo(false)

	c.Assert(getCompletion(c, info, []string{"test", "clean", "-"}), DeepEquals,
		[]string{"--option-ddd", "--option-eee", "-d", "-e"})
	c.Assert(getCompletion(c, genTestUsageInfo(true), []string{"test", "clean", "file", "-"}), DeepEquals,
		[]string{"--option-ddd", "--option-eee", "-d", "-e"})
	c.Assert(getCompletion(c, info, []string{"test", "clean", "--"}), DeepEquals,
		[]string{"--option-ddd", "--option-eee"})
	c.Assert(getCompletion(c, info, []string{"test", "-"}), DeepEquals,
		[]string{"--option-aaa", "--option-bbb", "--option-ccc", "-a", "-b"})
	c.Assert(getCompletion(c, genTestUsageInfo(true), []string{"test", "--option-bbb", "value", "clean", "-"}), DeepEquals,
		[]string{"--option-ddd", "--option-eee", "-d", "-e"})
}

func (s *BashSuite) TestRuntimeFileArgs(c *C) {
	info := genTestUsageInfo(false)

	c.Assert(getCompletion(c, info, []string{"test", "--option-bbb", ""}, "txt"), DeepEquals,
		[]string{"a.txt", "c.TXT", "sub"})
	c.Assert(getCompletion(c, info, []string{"test", "--option-bbb", ""}, "TXT"), DeepEquals,
		[]string{"a.txt", "c.TXT", "sub"})
	c.Assert(getCompletion(c, info, []string{"test", "--option-bbb=a"}, "txt"), DeepEquals,
		[]string{"--option-bbb=a.txt"})
	c.Assert(getCompletion(c, genTestUsageInfo(true), []string{"test", "print", ""}, "txt"), DeepEquals,
		[]string{"a.txt", "c.TXT", "sub"})
	c.Assert(getCompletion(c, info, []string{"test", "--option-bbb", ""}, "txt", "go"), DeepEquals,
		[]string{"a.txt", "b.go", "c.TXT", "sub"})
}

func (s *BashSuite) TestRuntimeUnknownBoundFallback(c *C) {
	info := usage.NewInfo("")

	info.AddCommand("clean", "Clean command")
	info.BoundOptions("clean", "unknown")
	info.AddOption("g:global", "Global option")

	c.Assert(getCompletion(c, info, []string{"test", "clean", "-"}), DeepEquals,
		[]string{"--global", "-g"})
}

func (s *BashSuite) TestRuntimeEndOfOptions(c *C) {
	info := genTestUsageInfo(false)

	c.Assert(getCompletion(c, info, []string{"test", "clean", "--", ""}), HasLen, 0)
	c.Assert(getCompletion(c, info, []string{"test", "clean", "--", "-"}), HasLen, 0)
	c.Assert(getCompletion(c, info, []string{"test", "--", "clean", "-"}), HasLen, 0)
	c.Assert(getCompletion(c, genTestUsageInfo(true), []string{"test", "clean", "--", ""}, "txt"), DeepEquals,
		[]string{"a.txt", "c.TXT", "sub"})
}

func (s *BashSuite) TestRuntimeOptionalOptionArgs(c *C) {
	info := usage.NewInfo("")

	info.AddCommand("clean", "Clean command")
	info.AddOption("m:mode", "Mode", "?mode")
	info.AddOption("g:global", "Global option")
	info.BoundOptions("clean", "m:mode")

	c.Assert(getCompletion(c, info, []string{"test", "--mode", ""}, "txt"), DeepEquals,
		[]string{"clean"})
	c.Assert(getCompletion(c, info, []string{"test", "--mode", "clean", "-"}), DeepEquals,
		[]string{"--mode", "-m"})
	c.Assert(getCompletion(c, info, []string{"test", "--mode=a"}, "txt"), DeepEquals,
		[]string{"--mode=a.txt"})
	c.Assert(getCompletion(c, info, []string{"test", "-m=a"}, "txt"), DeepEquals,
		[]string{"-m=a.txt"})
}

// getCompletion sources generated completion in Bash and returns COMPREPLY for
// the given command words
func getCompletion(c *C, info *usage.Info, words []string, fileExt ...string) []string {
	if runtime.GOOS == "windows" {
		c.Skip("Bash runtime tests are not supported on Windows")
	}

	bashBin, err := exec.LookPath("bash")
	if err != nil {
		c.Skip("Bash is not available: " + err.Error())
	}

	dir := c.MkDir()
	scriptPath := filepath.Join(dir, "completion.sh")
	script := Generate(info, "test", fileExt...)

	c.Assert(os.WriteFile(scriptPath, []byte(script), 0644), IsNil)
	c.Assert(os.WriteFile(filepath.Join(dir, "a.txt"), nil, 0644), IsNil)
	c.Assert(os.WriteFile(filepath.Join(dir, "b.go"), nil, 0644), IsNil)
	c.Assert(os.WriteFile(filepath.Join(dir, "c.TXT"), nil, 0644), IsNil)
	c.Assert(os.Mkdir(filepath.Join(dir, "sub"), 0755), IsNil)

	args := []string{
		"--noprofile", "--norc", "-c",
		`source "$1"; shift; COMP_WORDS=("$@"); COMP_CWORD=$((${#COMP_WORDS[@]} - 1)); ` +
			`_test; for reply in "${COMPREPLY[@]}" ; do printf '%s\n' "$reply" ; done`,
		"_", scriptPath,
	}
	args = append(args, words...)

	cmd := exec.Command(bashBin, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "BASH_ENV=")

	out, err := cmd.CombinedOutput()
	c.Assert(err, IsNil, Commentf("Bash output:\n%s", out))

	if len(out) == 0 {
		return nil
	}

	result := strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
	sort.Strings(result)

	return result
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
	info.AddOption("b:option-bbb", "Test option B", "bbb")
	info.AddOption("option-ccc", "Test option C")

	info.AddOption("d:option-ddd", "Test option D")
	info.AddOption("e:option-eee", "Test option E")

	info.BoundOptions("clean", "d:option-ddd", "e:option-eee", "unknown")

	return info
}
