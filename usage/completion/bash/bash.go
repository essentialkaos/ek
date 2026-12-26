// Package bash provides methods for generating bash completion
package bash

// ////////////////////////////////////////////////////////////////////////////////// //
//                                                                                    //
//                         Copyright (c) 2026 ESSENTIAL KAOS                          //
//      Apache License, Version 2.0 <https://www.apache.org/licenses/LICENSE-2.0>     //
//                                                                                    //
// ////////////////////////////////////////////////////////////////////////////////// //

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/essentialkaos/ek/v14/usage"
)

// ////////////////////////////////////////////////////////////////////////////////// //

// _BASH_TEMPLATE is template used for completion generation
const _BASH_TEMPLATE = `# Completion for {{COMPNAME}}
# This completion is automatically generated

_{{COMPNAME_SAFE}}() {
  local cur prev cmds opts arg_opts opt_arg_opts show_files file_glob end_opts cmd i opt prefix

  COMPREPLY=()
  cur="${COMP_WORDS[COMP_CWORD]}"
  prev="${COMP_WORDS[COMP_CWORD-1]}"

  cmds={{COMMANDS}}
  opts={{GLOBAL_OPTIONS}}
  arg_opts={{OPTION_ARGS}}
  opt_arg_opts={{OPT_ARG_OPTIONS}}
  show_files="{{SHOW_FILES}}"
  file_glob={{FILE_GLOB}}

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

{{COMMANDS_HANDLERS}}

  if [[ -z "$end_opts" ]] ; then
    if [[ $cur == -* && $cur == *=* ]] ; then
      opt="${cur%%=*}"
      if [[ " $arg_opts $opt_arg_opts " == *" $opt "* ]] ; then
        prefix="${opt}="
        _{{COMPNAME_SAFE}}_filedir "${cur#*=}" "$file_glob"
        for ((i=0; i<${#COMPREPLY[@]}; i++)); do
          COMPREPLY[i]="${prefix}${COMPREPLY[i]}"
        done
        return 0
      fi
    fi

    if [[ " $arg_opts " == *" $prev "* ]] ; then
      _{{COMPNAME_SAFE}}_filedir "$cur" "$file_glob"
      return 0
    fi

    if [[ $cur == -* ]] ; then
      COMPREPLY=($(compgen -W "$opts" -- "$cur"))
      return 0
    fi
  fi

  _{{COMPNAME_SAFE}}_filter "$cmds" "$opts" "$show_files" "$file_glob" "$cmd" "$cur" "$end_opts"
}

_{{COMPNAME_SAFE}}_filter() {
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
      _{{COMPNAME_SAFE}}_filedir "$cur" "$file_glob"
    fi

    return 0
  fi

  if [[ -n "$cmds" && -z "$cmd" ]] ; then
    COMPREPLY=($(compgen -W "$cmds" -- "$cur"))
    return 0
  fi

  if [[ -n "$show_files" ]] ; then
    _{{COMPNAME_SAFE}}_filedir "$cur" "$file_glob"
  fi
}

_{{COMPNAME_SAFE}}_filedir() {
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

complete -F _{{COMPNAME_SAFE}} {{COMPNAME_QUOTED}} {{COMP_OPTS}}
`

// ////////////////////////////////////////////////////////////////////////////////// //

// Generate generates Bash completion code
func Generate(info *usage.Info, name string, fileExt ...string) string {
	var showFiles, compOpts string
	fileGlob := "''"

	if len(info.Args) != 0 {
		showFiles = "true"
	}

	if len(info.Args) != 0 || hasOptionsWithArgs(info) {
		compOpts = "-o filenames"

		if ext := buildFileExt(fileExt); ext != "" {
			fileGlob = quoteShellString(ext)
		}
	}

	return strings.NewReplacer(
		"{{COMPNAME_SAFE}}", sanitizeIdentifier(name),
		"{{COMPNAME_QUOTED}}", quoteShellString(name),
		"{{COMPNAME}}", sanitizeComment(name),
		"{{COMMANDS}}", quoteShellString(genCommandsList(info)),
		"{{GLOBAL_OPTIONS}}", quoteShellString(genGlobalOptionsList(info)),
		"{{OPTION_ARGS}}", quoteShellString(genOptionsWithArgsList(info)),
		"{{OPT_ARG_OPTIONS}}", quoteShellString(genOptionalOptionsWithArgsList(info)),
		"{{COMMANDS_HANDLERS}}", genCommandsHandlers(info),
		"{{SHOW_FILES}}", showFiles,
		"{{FILE_GLOB}}", fileGlob,
		"{{COMP_OPTS}}", compOpts,
	).Replace(_BASH_TEMPLATE)
}

// ////////////////////////////////////////////////////////////////////////////////// //

// buildFileExt returns file extension pattern for given extensions
func buildFileExt(fileExt []string) string {
	var parts []string

	for _, ext := range fileExt {
		if ext != "" {
			parts = append(parts, ext)
		}
	}

	switch len(parts) {
	case 0:
		return ""
	case 1:
		return parts[0]
	default:
		return "@(" + strings.Join(parts, "|") + ")"
	}
}

// ////////////////////////////////////////////////////////////////////////////////// //

// genGlobalOptionsList generates list with global options
func genGlobalOptionsList(info *usage.Info) string {
	var result []string

	nonGlobalOptions := make(map[string]bool)

	for _, cmd := range info.Commands {
		for _, opt := range cmd.BoundOptions {
			nonGlobalOptions[opt] = true
		}
	}

	for _, opt := range info.Options {
		if nonGlobalOptions[opt.Long] {
			continue
		}

		result = append(result, getOptionTokens(opt)...)
	}

	return strings.Join(result, " ")
}

// genCommandsHandlers generates command handler
func genCommandsHandlers(info *usage.Info) string {
	var buf bytes.Buffer
	var hasHandlers bool

	for _, cmd := range info.Commands {
		options := getBoundOptionTokens(cmd, info)

		if len(options) == 0 {
			continue
		}

		if !hasHandlers {
			buf.WriteString("  case $cmd in\n")
			hasHandlers = true
		}

		buf.WriteString(genCommandHandler(cmd, options))
	}

	if !hasHandlers {
		return ""
	}

	buf.WriteString("  esac")

	return buf.String()
}

// genCommandHandler generates handler for given command
func genCommandHandler(cmd *usage.Command, options []string) string {
	var buf bytes.Buffer

	fmt.Fprintf(&buf, "    %s)\n", quoteShellString(cmd.Name))
	fmt.Fprintf(&buf, "      opts=%s\n", quoteShellString(strings.Join(options, " ")))
	buf.WriteString("      ;;\n\n")

	return buf.String()
}

// getCommandsList returns slice with available commands
func genCommandsList(info *usage.Info) string {
	var result []string

	for _, command := range info.Commands {
		result = append(result, command.Name)
	}

	return strings.Join(result, " ")
}

// isCommandHandlersRequired returns true if commands have bound options
func isCommandHandlersRequired(info *usage.Info) bool {
	for _, cmd := range info.Commands {
		if len(getBoundOptionTokens(cmd, info)) != 0 {
			return true
		}
	}

	return false
}

// getBoundOptionTokens returns all supported forms of options bound to the
// given command
func getBoundOptionTokens(cmd *usage.Command, info *usage.Info) []string {
	var options []string
	seen := make(map[string]bool)

	for _, optName := range cmd.BoundOptions {
		opt := info.GetOption(optName)

		if opt == nil || seen[opt.Long] {
			continue
		}

		seen[opt.Long] = true
		options = append(options, getOptionTokens(opt)...)
	}

	return options
}

// genOptionsWithArgsList generates list of options that require an argument
func genOptionsWithArgsList(info *usage.Info) string {
	return genOptionsByArgType(info, false)
}

// genOptionalOptionsWithArgsList generates list of options that accept an
// optional argument
func genOptionalOptionsWithArgsList(info *usage.Info) string {
	return genOptionsByArgType(info, true)
}

// genOptionsByArgType generates list of options with required or optional
// argument
func genOptionsByArgType(info *usage.Info, optional bool) string {
	var result []string

	for _, opt := range info.Options {
		if opt.Arg == "" || strings.HasPrefix(opt.Arg, "?") != optional {
			continue
		}

		result = append(result, getOptionTokens(opt)...)
	}

	return strings.Join(result, " ")
}

// getOptionTokens returns all supported forms of the given option
func getOptionTokens(opt *usage.Option) []string {
	tokens := []string{"--" + opt.Long}

	if opt.Short != "" {
		tokens = append(tokens, "-"+opt.Short)
	}

	return tokens
}

// hasOptionsWithArgs returns true if any option accepts an argument
func hasOptionsWithArgs(info *usage.Info) bool {
	for _, opt := range info.Options {
		if opt.Arg != "" {
			return true
		}
	}

	return false
}

// quoteShellString returns a single-quoted shell literal
func quoteShellString(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// sanitizeIdentifier replaces characters invalid in a shell function name
func sanitizeIdentifier(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z',
			r >= '0' && r <= '9', r == '_':
			return r
		default:
			return '_'
		}
	}, s)
}

// sanitizeComment replaces line breaks to avoid shell code injection in comments
func sanitizeComment(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' {
			return ' '
		}

		return r
	}, s)
}
