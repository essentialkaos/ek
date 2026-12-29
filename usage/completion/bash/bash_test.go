package bash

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
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/essentialkaos/ek/v14/options"
	"github.com/essentialkaos/ek/v14/usage"

	. "github.com/essentialkaos/check"
)

// ////////////////////////////////////////////////////////////////////////////////// //

const _RESULT_FILES = `# Completion for test
# This completion is automatically generated

_test() {
  local cur prev cmds opts arg_opts opt_arg_opts show_files file_glob end_opts cmd i opt prefix used_opts opt_word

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
  used_opts=""
  for ((i=1; i<COMP_CWORD; i++)); do
    if [[ "${COMP_WORDS[i]}" == "--" && -z "$end_opts" ]] ; then
      end_opts="true"
      continue
    fi

    if [[ -z "$end_opts" && "${COMP_WORDS[i]}" == -?* ]] ; then
      opt_word="${COMP_WORDS[i]%%=*}"
      used_opts+=" $opt_word "

      if [[ "${COMP_WORDS[i]}" != *=* ]] ; then
        if [[ " $arg_opts " == *" $opt_word "* ]] ; then
          i=$((i+1))
        elif [[ " $opt_arg_opts " == *" $opt_word "* && $((i + 1)) -lt $COMP_CWORD \
          && "${COMP_WORDS[i+1]}" != -* ]] ; then
          i=$((i+1))
        fi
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
      _test_complete "$opts" "$cur"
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
        _test_complete "$opts" "$cur"
      fi
    else
      _test_filedir "$cur" "$file_glob"
    fi

    return 0
  fi

  if [[ -n "$cmds" && -z "$cmd" ]] ; then
    _test_complete "$cmds" "$cur"
    return 0
  fi

  if [[ -n "$show_files" ]] ; then
    _test_filedir "$cur" "$file_glob"
  fi
}

_test_complete() {
  local list="$1"
  local cur="$2"
  local token
  local -a tokens

  COMPREPLY=()

  IFS=' ' read -r -a tokens <<< "$list"

  for token in "${tokens[@]}" ; do
    if [[ $token == "$cur"* ]] ; then
      COMPREPLY+=("$token")
    fi
  done
}
_test_dequote() {
  local value="$1"
  local result=""
  local quote=""
  local char i

  for ((i = 0; i < ${#value}; i++)); do
    char="${value:i:1}"

    if [[ -n "$quote" ]] ; then
      if [[ "$char" == "$quote" ]] ; then
        quote=""
      elif [[ "$quote" == '"' && "$char" == '\' && $((i + 1)) -lt ${#value} ]] ; then
        i=$((i + 1))
        result+="${value:i:1}"
      else
        result+="$char"
      fi
    else
      case "$char" in
        '\')
          if [[ $((i + 1)) -lt ${#value} ]] ; then
            i=$((i + 1))
            result+="${value:i:1}"
          fi
          ;;
        "'" | '"')
          quote="$char"
          ;;
        *)
          result+="$char"
          ;;
      esac
    fi
  done

  printf '%s' "$result"
}
_test_filedir() {
  local value="$1"
  local file_glob="$2"
  local file ext reply found nocasematch_set
  local -a exts

  value=$(_test_dequote "$value")

  if [[ -n "$file_glob" ]] ; then
    nocasematch_set=""
    if shopt -q nocasematch ; then
      nocasematch_set="true"
    fi

    shopt -s nocasematch

    IFS=' ' read -r -a exts <<< "$file_glob"

    for ext in "${exts[@]}" ; do
      while IFS= read -r file ; do
        [[ $file == *.${ext} ]] || continue
        [[ -d "$file" ]] && continue

        found=""
        for reply in "${COMPREPLY[@]}" ; do
          if [ "$reply" = "$file" ] ; then
            found="true"
            break
          fi
        done

        [[ -n "$found" ]] && continue
        COMPREPLY+=("$file")
      done < <(compgen -f -- "$value")
    done

    if [[ -z "$nocasematch_set" ]] ; then
      shopt -u nocasematch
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
  local cur prev cmds opts arg_opts opt_arg_opts show_files file_glob end_opts cmd i opt prefix used_opts opt_word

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
  used_opts=""
  for ((i=1; i<COMP_CWORD; i++)); do
    if [[ "${COMP_WORDS[i]}" == "--" && -z "$end_opts" ]] ; then
      end_opts="true"
      continue
    fi

    if [[ -z "$end_opts" && "${COMP_WORDS[i]}" == -?* ]] ; then
      opt_word="${COMP_WORDS[i]%%=*}"
      used_opts+=" $opt_word "

      if [[ "${COMP_WORDS[i]}" != *=* ]] ; then
        if [[ " $arg_opts " == *" $opt_word "* ]] ; then
          i=$((i+1))
        elif [[ " $opt_arg_opts " == *" $opt_word "* && $((i + 1)) -lt $COMP_CWORD \
          && "${COMP_WORDS[i+1]}" != -* ]] ; then
          i=$((i+1))
        fi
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
      _test_complete "$opts" "$cur"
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
        _test_complete "$opts" "$cur"
      fi
    else
      _test_filedir "$cur" "$file_glob"
    fi

    return 0
  fi

  if [[ -n "$cmds" && -z "$cmd" ]] ; then
    _test_complete "$cmds" "$cur"
    return 0
  fi

  if [[ -n "$show_files" ]] ; then
    _test_filedir "$cur" "$file_glob"
  fi
}

_test_complete() {
  local list="$1"
  local cur="$2"
  local token
  local -a tokens

  COMPREPLY=()

  IFS=' ' read -r -a tokens <<< "$list"

  for token in "${tokens[@]}" ; do
    if [[ $token == "$cur"* ]] ; then
      COMPREPLY+=("$token")
    fi
  done
}
_test_dequote() {
  local value="$1"
  local result=""
  local quote=""
  local char i

  for ((i = 0; i < ${#value}; i++)); do
    char="${value:i:1}"

    if [[ -n "$quote" ]] ; then
      if [[ "$char" == "$quote" ]] ; then
        quote=""
      elif [[ "$quote" == '"' && "$char" == '\' && $((i + 1)) -lt ${#value} ]] ; then
        i=$((i + 1))
        result+="${value:i:1}"
      else
        result+="$char"
      fi
    else
      case "$char" in
        '\')
          if [[ $((i + 1)) -lt ${#value} ]] ; then
            i=$((i + 1))
            result+="${value:i:1}"
          fi
          ;;
        "'" | '"')
          quote="$char"
          ;;
        *)
          result+="$char"
          ;;
      esac
    fi
  done

  printf '%s' "$result"
}
_test_filedir() {
  local value="$1"
  local file_glob="$2"
  local file ext reply found nocasematch_set
  local -a exts

  value=$(_test_dequote "$value")

  if [[ -n "$file_glob" ]] ; then
    nocasematch_set=""
    if shopt -q nocasematch ; then
      nocasematch_set="true"
    fi

    shopt -s nocasematch

    IFS=' ' read -r -a exts <<< "$file_glob"

    for ext in "${exts[@]}" ; do
      while IFS= read -r file ; do
        [[ $file == *.${ext} ]] || continue
        [[ -d "$file" ]] && continue

        found=""
        for reply in "${COMPREPLY[@]}" ; do
          if [ "$reply" = "$file" ] ; then
            found="true"
            break
          fi
        done

        [[ -n "$found" ]] && continue
        COMPREPLY+=("$file")
      done < <(compgen -f -- "$value")
    done

    if [[ -z "$nocasematch_set" ]] ; then
      shopt -u nocasematch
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
	c.Assert(strings.Contains(completion, "file_glob='txt go'"), Equals, true)
}

func (s *BashSuite) TestAuxi(c *C) {
	info := usage.NewInfo("")

	c.Assert(genCommandsHandlers(info, nil), Equals, "")
	c.Assert(strings.Contains(Generate(info, "test"), "  done\n\n  if [[ -z \"$end_opts\" ]] ; then"), Equals, true)
	c.Assert(strings.Contains(Generate(info, "test"), "\n\n\n"), Equals, false)
	c.Assert(hasOptionsWithArgs(info, nil), Equals, false)
	c.Assert(genOptionsWithArgsList(info, nil), Equals, "")
	c.Assert(buildFileExt(nil), Equals, "")
	c.Assert(buildFileExt([]string{""}), Equals, "")
	c.Assert(buildFileExt([]string{"txt"}), Equals, "txt")
	c.Assert(buildFileExt([]string{"txt", "", "go"}), Equals, "txt go")

	info.AddOption("d:dir", "Directory", "path")
	info.AddOption("m:mode", "Mode", "?mode")

	c.Assert(hasOptionsWithArgs(info, nil), Equals, true)
	c.Assert(genOptionsWithArgsList(info, nil), Equals, "--dir -d")
	c.Assert(genOptionalOptionsWithArgsList(info, nil), Equals, "--mode -m")
	c.Assert(getOptionTokens(&usage.Option{Long: "dir", Short: "d"}, nil), DeepEquals, []string{"--dir", "-d"})
	c.Assert(getOptionTokens(&usage.Option{Long: "dir"}, nil), DeepEquals, []string{"--dir"})
}

func (s *BashSuite) TestCommandHandlers(c *C) {
	info := usage.NewInfo("")

	info.AddCommand("clean", "Clean command")
	info.AddCommand("run", "Run command")
	info.BoundOptions("clean", "unknown")

	c.Assert(genCommandsHandlers(info, nil), Equals, "")

	info.AddOption("d:dir", "Directory", "path")
	info.BoundOptions("run", "d:dir", "d:dir", "unknown")

	c.Assert(genCommandsHandlers(info, nil), Equals,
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

func (s *BashSuite) TestSyntax(c *C) {
	if runtime.GOOS == "windows" {
		c.Skip("Bash syntax tests are not supported on Windows")
	}

	bashBin, err := exec.LookPath("bash")
	if err != nil {
		c.Skip("Bash is not available: " + err.Error())
	}

	var scripts []string

	scripts = append(scripts, Generate(genTestUsageInfo(true), "test", "[sr]pm"))
	scripts = append(scripts, Generate(usage.NewInfo(""), "test"))

	escInfo := usage.NewInfo("")

	escInfo.AddCommand("run'me", "Run\ncommand")
	escInfo.AddOption("o:out$(x)", "User's output\nnext", "path")
	escInfo.BoundOptions("run'me", "o:out$(x)")

	scripts = append(scripts, Generate(escInfo, "my-app$(id)", "txt", "go"))

	optInfo := usage.NewInfo("")

	optInfo.AddCommand("clean", "Clean command")
	optInfo.AddOption("a:alpha", "Alpha")
	optInfo.BoundOptions("clean", "a:alpha")

	scripts = append(scripts, GenerateWithOptions(optInfo, options.Map{
		"a:alpha": {Type: options.BOOL, Alias: "x:extra", Conflicts: "a:alpha"},
	}, "test", "txt"))

	dir := c.MkDir()
	scriptPath := filepath.Join(dir, "completion.sh")

	for _, script := range scripts {
		c.Assert(strings.Contains(script, "\n\n\n"), Equals, false)
		c.Assert(os.WriteFile(scriptPath, []byte(script), 0644), IsNil)

		cmd := exec.Command(bashBin, "--noprofile", "--norc", "-n", scriptPath)
		out, err := cmd.CombinedOutput()
		c.Assert(err, IsNil, Commentf("Bash output:\n%s\nScript:\n%s", out, script))
	}
}

func (s *BashSuite) TestRuntimeUnsafeValues(c *C) {
	info := usage.NewInfo("")

	info.AddCommand("run'me", "Run command")
	info.AddOption("o:out$(x)", "Output", "path")

	c.Assert(getCompletion(c, info, []string{"test", "ru"}), DeepEquals, []string{"run'me"})
	c.Assert(getCompletion(c, info, []string{"test", "-"}), DeepEquals, []string{"--out$(x)", "-o"})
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
	c.Assert(getCompletionWithFiles(c, genTestUsageInfo(true), nil, []string{"rpm", "x.spm", "y.rpm"},
		[]string{"test", "clean", ""}, "[sr]pm"), DeepEquals,
		[]string{"sub", "x.spm", "y.rpm"})
	c.Assert(getCompletionWithFiles(c, genTestUsageInfo(true), nil,
		[]string{"foo bar.txt", "a'b.txt"}, []string{"test", "clean", "foo\\ b"}, "txt"), DeepEquals,
		[]string{"foo bar.txt"})
	c.Assert(getCompletionWithFiles(c, genTestUsageInfo(true), nil,
		[]string{"foo bar.txt", "a'b.txt"}, []string{"test", "clean", "'foo b"}, "txt"), DeepEquals,
		[]string{"foo bar.txt"})
	c.Assert(getCompletionWithFiles(c, genTestUsageInfo(true), nil,
		[]string{"foo bar.txt", "a'b.txt"}, []string{"test", "clean", `a\'b`}, "txt"), DeepEquals,
		[]string{"a'b.txt"})
	c.Assert(getCompletionWithFixtures(c, genTestUsageInfo(true), nil, nil, []string{"sub.txt"},
		[]string{"test", "clean", ""}, "txt"), DeepEquals,
		[]string{"a.txt", "c.TXT", "sub", "sub.txt"})
}

func (s *BashSuite) TestRuntimeFileArgsCaseSensitive(c *C) {
	if isCaseInsensitiveFS(c.MkDir()) {
		c.Skip("Case-insensitive file system is not supported")
	}

	info := genTestUsageInfo(false)

	c.Assert(getCompletionWithFiles(c, info, nil, []string{"A.txt"},
		[]string{"test", "--option-bbb", ""}, "txt"), DeepEquals,
		[]string{"A.txt", "a.txt", "c.TXT", "sub"})
}

func (s *BashSuite) TestRuntimeUnknownBoundFallback(c *C) {
	info := usage.NewInfo("")

	info.AddCommand("clean", "Clean command")
	info.BoundOptions("clean", "unknown")
	info.AddOption("g:global", "Global option")

	c.Assert(getCompletion(c, info, []string{"test", "clean", "-"}), DeepEquals,
		[]string{"--global", "-g"})
}

func (s *BashSuite) TestRuntimeCommandArgs(c *C) {
	info := usage.NewInfo("")

	info.AddCommand("read", "Read file", "file")

	completion := Generate(info, "test", "txt")

	c.Assert(strings.Contains(completion, "      show_files=\"true\"\n"), Equals, true)
	c.Assert(strings.Contains(completion, "-o filenames"), Equals, true)
	c.Assert(strings.Contains(completion, "file_glob='txt'"), Equals, true)
	c.Assert(getCompletion(c, info, []string{"test", "read", ""}, "txt"), DeepEquals,
		[]string{"a.txt", "c.TXT", "sub"})
}

func (s *BashSuite) TestRuntimeLoneDash(c *C) {
	info := genTestUsageInfo(false)

	c.Assert(strings.Contains(Generate(info, "test"), `"${COMP_WORDS[i]}" == -?*`), Equals, true)
	c.Assert(getCompletion(c, info, []string{"test", "-", "clean", "-"}), DeepEquals,
		[]string{"--option-ddd", "--option-eee", "-d", "-e"})

	infoFiles := genTestUsageInfo(true)

	c.Assert(getCompletion(c, infoFiles, []string{"test", "-", "clean", ""}, "txt"), DeepEquals,
		[]string{"a.txt", "c.TXT", "sub"})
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
		[]string{"--global", "-g"})
	c.Assert(getCompletion(c, info, []string{"test", "--mode", "fast", "clean", "-"}), DeepEquals,
		[]string{"--mode", "-m"})
	c.Assert(getCompletion(c, info, []string{"test", "--mode=a"}, "txt"), DeepEquals,
		[]string{"--mode=a.txt"})
	c.Assert(getCompletion(c, info, []string{"test", "-m=a"}, "txt"), DeepEquals,
		[]string{"-m=a.txt"})

	mixedInfo := usage.NewInfo("")

	mixedInfo.AddCommand("clean", "Clean command")
	mixedInfo.AddOption("m:mode", "Mode")
	mixedInfo.AddOption("g:global", "Global option")
	mixedInfo.BoundOptions("clean", "m:mode")

	mixedOpts := options.Map{"m:mode": {Type: options.MIXED}}

	c.Assert(getCompletionWithOptions(c, mixedInfo, mixedOpts,
		[]string{"test", "--mode", "clean", "-"}, "txt"), DeepEquals,
		[]string{"--global", "-g"})
	c.Assert(getCompletionWithOptions(c, mixedInfo, mixedOpts,
		[]string{"test", "--mode", "fast", "clean", "-"}, "txt"), DeepEquals,
		[]string{"--mode", "-m"})
}

func (s *BashSuite) TestOptionsMap(c *C) {
	info := usage.NewInfo("")

	info.AddOption("a:alpha", "Alpha")
	info.AddOption("b:beta", "Beta")
	info.AddOption("g:gamma", "Gamma")
	info.AddOption("d:dir", "Directory", "path")

	opts := options.Map{
		"a:alpha": {Type: options.BOOL, Alias: "x:extra", Conflicts: "b:beta"},
		"b:beta":  {Type: options.BOOL},
		"g:gamma": {Type: options.BOOL},
		"d:dir":   {Type: options.STRING, Alias: "dest"},
	}

	completion := GenerateWithOptions(info, opts, "test", "txt")

	c.Assert(strings.Contains(completion, `opts='--alpha -a --extra -x --beta -b --gamma -g --dir -d --dest'`),
		Equals, true)
	c.Assert(strings.Contains(completion, `arg_opts='--dir -d --dest'`), Equals, true)
	c.Assert(strings.Contains(completion,
		`_test_filter_conflicts "$opts" "$used_opts" '--alpha -a --extra -x' '--beta -b'`),
		Equals, true)
	c.Assert(strings.Contains(completion,
		`_test_filter_conflicts "$opts" "$used_opts" '--beta -b' '--alpha -a --extra -x'`),
		Equals, true)

	c.Assert(getCompletionWithOptions(c, info, opts, []string{"test", "-"}), DeepEquals,
		[]string{"--alpha", "--beta", "--dest", "--dir", "--extra", "--gamma", "-a", "-b", "-d", "-g", "-x"})
	c.Assert(getCompletionWithOptions(c, info, opts, []string{"test", "--alpha", "-"}), DeepEquals,
		[]string{"--alpha", "--dest", "--dir", "--extra", "--gamma", "-a", "-d", "-g", "-x"})
	c.Assert(getCompletionWithOptions(c, info, opts, []string{"test", "-x", "-"}), DeepEquals,
		[]string{"--alpha", "--dest", "--dir", "--extra", "--gamma", "-a", "-d", "-g", "-x"})
	c.Assert(getCompletionWithOptions(c, info, opts, []string{"test", "--beta", "-"}), DeepEquals,
		[]string{"--beta", "--dest", "--dir", "--gamma", "-b", "-d", "-g"})
	c.Assert(getCompletionWithOptions(c, info, opts, []string{"test", "--dest", ""}, "txt"), DeepEquals,
		[]string{"a.txt", "c.TXT", "sub"})
	c.Assert(getCompletionWithOptions(c, info, opts, []string{"test", "--dest=a"}, "txt"), DeepEquals,
		[]string{"--dest=a.txt"})
}

func (s *BashSuite) TestOptionsMapTypes(c *C) {
	info := usage.NewInfo("")

	info.AddOption("s:string", "String option")
	info.AddOption("x:extra", "Extra option", "arg")
	info.AddOption("m:mixed", "Mixed option")

	opts := options.Map{
		"s:string": {Type: options.STRING},
		"x:extra":  {Type: options.BOOL},
		"m:mixed":  {Type: options.MIXED},
	}

	completion := GenerateWithOptions(info, opts, "test", "txt")

	c.Assert(strings.Contains(completion, `opts='--string -s --extra -x --mixed -m'`), Equals, true)
	c.Assert(strings.Contains(completion, `arg_opts='--string -s'`), Equals, true)
	c.Assert(strings.Contains(completion, `opt_arg_opts='--mixed -m'`), Equals, true)

	c.Assert(getCompletionWithOptions(c, info, opts, []string{"test", "--string", ""}, "txt"), DeepEquals,
		[]string{"a.txt", "c.TXT", "sub"})
	c.Assert(getCompletionWithOptions(c, info, opts, []string{"test", "--extra", ""}, "txt"), HasLen, 0)
	c.Assert(getCompletionWithOptions(c, info, opts, []string{"test", "--mixed=a"}, "txt"), DeepEquals,
		[]string{"--mixed=a.txt"})
}

func (s *BashSuite) TestOptionsMapEdges(c *C) {
	c.Assert(getOptionTokens(&usage.Option{Long: "foo"},
		options.Map{"foo": {Alias: "bar bar"}}), DeepEquals,
		[]string{"--foo", "--bar"})
	c.Assert(getOptionTokens(&usage.Option{Long: "foo", Short: "f"},
		options.Map{"f:foo": {Alias: "f:foo f:foo"}}), DeepEquals,
		[]string{"--foo", "-f"})
	c.Assert(parseOptionList([]string{"x"}), DeepEquals, []string{"x"})
	c.Assert(optionRefTokens([]optionRef{
		{long: "a"},
		{long: "a", short: "a"},
		{long: "a", short: "a"},
	}), DeepEquals, []string{"--a", "-a"})

	_, conflicts := getConflictData(options.Map{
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

	c.Assert(genConflictsHandler(nil, nil, "test"), Equals, "")
	c.Assert(genConflictsFunc(nil, "test"), Equals, "")
	c.Assert(genConflictsHandler(
		map[string][]optionRef{},
		map[string][]optionRef{"a": {{long: "b"}}},
		"test",
	), Equals, "")
	c.Assert(genConflictsHandler(
		map[string][]optionRef{"a": {{long: "a"}}},
		map[string][]optionRef{"a": {}},
		"test",
	), Equals, "")
}

// getCompletion sources generated completion in Bash and returns COMPREPLY for
// the given command words
func getCompletion(c *C, info *usage.Info, words []string, fileExt ...string) []string {
	return getCompletionWithOptions(c, info, nil, words, fileExt...)
}

// getCompletionWithOptions sources generated completion in Bash and returns
// COMPREPLY for the given command words
func getCompletionWithOptions(c *C, info *usage.Info, opts options.Map, words []string, fileExt ...string) []string {
	return getCompletionWithFiles(c, info, opts, nil, words, fileExt...)
}

// getCompletionWithFiles sources generated completion in Bash with extra
// fixture files and returns COMPREPLY for the given command words
func getCompletionWithFiles(c *C, info *usage.Info, opts options.Map, files []string, words []string, fileExt ...string) []string {
	return getCompletionWithFixtures(c, info, opts, files, nil, words, fileExt...)
}

// getCompletionWithFixtures sources generated completion in Bash with extra
// fixture files and directories and returns COMPREPLY for the given command words
func getCompletionWithFixtures(c *C, info *usage.Info, opts options.Map, files, dirs []string, words []string, fileExt ...string) []string {
	if runtime.GOOS == "windows" {
		c.Skip("Bash runtime tests are not supported on Windows")
	}

	bashBin, err := exec.LookPath("bash")
	if err != nil {
		c.Skip("Bash is not available: " + err.Error())
	}

	dir := c.MkDir()
	scriptPath := filepath.Join(dir, "completion.sh")
	script := GenerateWithOptions(info, opts, "test", fileExt...)

	c.Assert(os.WriteFile(scriptPath, []byte(script), 0644), IsNil)
	c.Assert(os.WriteFile(filepath.Join(dir, "a.txt"), nil, 0644), IsNil)
	c.Assert(os.WriteFile(filepath.Join(dir, "b.go"), nil, 0644), IsNil)
	c.Assert(os.WriteFile(filepath.Join(dir, "c.TXT"), nil, 0644), IsNil)
	c.Assert(os.Mkdir(filepath.Join(dir, "sub"), 0755), IsNil)

	for _, file := range files {
		c.Assert(os.WriteFile(filepath.Join(dir, file), nil, 0644), IsNil)
	}

	for _, subdir := range dirs {
		c.Assert(os.Mkdir(filepath.Join(dir, subdir), 0755), IsNil)
	}

	args := []string{
		"--noprofile", "--norc", "-c",
		`source "$1"; shift; COMP_WORDS=("$@"); COMP_CWORD=$((${#COMP_WORDS[@]} - 1)); ` +
			`_test; for reply in "${COMPREPLY[@]}" ; do printf '%s\n' "$reply" ; done`,
		"_", scriptPath,
	}
	args = append(args, words...)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, bashBin, args...)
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

// isCaseInsensitiveFS returns true when the given directory resides on a
// case-insensitive file system
func isCaseInsensitiveFS(dir string) bool {
	err := os.WriteFile(filepath.Join(dir, "probe"), nil, 0644)
	if err != nil {
		return false
	}

	_, err = os.Stat(filepath.Join(dir, "PROBE"))

	return err == nil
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
