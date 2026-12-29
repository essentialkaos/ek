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
	"sort"
	"strings"

	"github.com/essentialkaos/ek/v14/options"
	"github.com/essentialkaos/ek/v14/sortutil"
	"github.com/essentialkaos/ek/v14/usage"
)

// ////////////////////////////////////////////////////////////////////////////////// //

// _BASH_TEMPLATE is template used for completion generation
const _BASH_TEMPLATE = `# Completion for {{COMPNAME}}
# This completion is automatically generated

_{{COMPNAME_SAFE}}() {
  local cur prev cmds opts arg_opts opt_arg_opts show_files file_glob end_opts cmd i opt prefix used_opts opt_word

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
{{HANDLERS_BLOCK}}  if [[ -z "$end_opts" ]] ; then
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
      _{{COMPNAME_SAFE}}_complete "$opts" "$cur"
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
        _{{COMPNAME_SAFE}}_complete "$opts" "$cur"
      fi
    else
      _{{COMPNAME_SAFE}}_filedir "$cur" "$file_glob"
    fi

    return 0
  fi

  if [[ -n "$cmds" && -z "$cmd" ]] ; then
    _{{COMPNAME_SAFE}}_complete "$cmds" "$cur"
    return 0
  fi

  if [[ -n "$show_files" ]] ; then
    _{{COMPNAME_SAFE}}_filedir "$cur" "$file_glob"
  fi
}
{{CONFLICTS_FUNC}}
_{{COMPNAME_SAFE}}_complete() {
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
_{{COMPNAME_SAFE}}_dequote() {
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
_{{COMPNAME_SAFE}}_filedir() {
  local value="$1"
  local file_glob="$2"
  local file ext reply found nocasematch_set
  local -a exts

  value=$(_{{COMPNAME_SAFE}}_dequote "$value")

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

complete -F _{{COMPNAME_SAFE}} {{COMPNAME_QUOTED}} {{COMP_OPTS}}
`

// ////////////////////////////////////////////////////////////////////////////////// //

// Generate generates Bash completion code. Optional fileExt arguments define
// file extensions accepted as positional arguments and option values.
func Generate(info *usage.Info, name string, fileExt ...string) string {
	return GenerateWithOptions(info, nil, name, fileExt...)
}

// GenerateWithOptions generates Bash completion code using options map metadata.
// Optional fileExt arguments define file extensions accepted as positional
// arguments and option values.
func GenerateWithOptions(info *usage.Info, opts options.Map, name string, fileExt ...string) string {
	var showFiles, compOpts string
	fileGlob := "''"

	if len(info.Args) != 0 {
		showFiles = "true"
	}

	if len(info.Args) != 0 || hasCommandsWithArgs(info) || hasOptionsWithArgs(info, opts) {
		compOpts = "-o filenames"

		ext := buildFileExt(fileExt)

		if ext != "" {
			fileGlob = quoteShellString(ext)
		}
	}

	safeName := sanitizeIdentifier(name)
	defs, conflicts := getConflictData(opts)

	return strings.NewReplacer(
		"{{COMPNAME_SAFE}}", safeName,
		"{{COMPNAME_QUOTED}}", quoteShellString(name),
		"{{COMPNAME}}", sanitizeComment(name),
		"{{COMMANDS}}", quoteShellString(genCommandsList(info)),
		"{{GLOBAL_OPTIONS}}", quoteShellString(genGlobalOptionsList(info, opts)),
		"{{OPTION_ARGS}}", quoteShellString(genOptionsWithArgsList(info, opts)),
		"{{OPT_ARG_OPTIONS}}", quoteShellString(genOptionalOptionsWithArgsList(info, opts)),
		"{{HANDLERS_BLOCK}}", genHandlersBlock(info, opts, defs, conflicts, safeName),
		"{{CONFLICTS_FUNC}}", genConflictsFunc(conflicts, safeName),
		"{{SHOW_FILES}}", showFiles,
		"{{FILE_GLOB}}", fileGlob,
		"{{COMP_OPTS}}", compOpts,
	).Replace(_BASH_TEMPLATE)
}

// genHandlersBlock generates command and conflict handlers block
func genHandlersBlock(info *usage.Info, opts options.Map, defs, conflicts map[string][]optionRef, safeName string) string {
	handlers := genCommandsHandlers(info, opts)
	conflictsHandler := genConflictsHandler(defs, conflicts, safeName)

	switch {
	case handlers == "" && conflictsHandler == "":
		return "\n"
	case handlers == "":
		return "\n" + conflictsHandler + "\n"
	case conflictsHandler == "":
		return "\n" + handlers + "\n\n"
	default:
		return "\n" + handlers + "\n" + conflictsHandler + "\n"
	}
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

	return strings.Join(parts, " ")
}

// ////////////////////////////////////////////////////////////////////////////////// //

// genGlobalOptionsList generates list with global options
func genGlobalOptionsList(info *usage.Info, opts options.Map) string {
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

		result = append(result, getOptionTokens(opt, opts)...)
	}

	return strings.Join(result, " ")
}

// genCommandsHandlers generates command handlers
func genCommandsHandlers(info *usage.Info, opts options.Map) string {
	var buf bytes.Buffer
	var hasHandlers bool

	for _, cmd := range info.Commands {
		options := getBoundOptionTokens(cmd, info, opts)
		hasFiles := len(cmd.Args) != 0

		if len(options) == 0 && !hasFiles {
			continue
		}

		if !hasHandlers {
			buf.WriteString("  case $cmd in\n")
			hasHandlers = true
		}

		buf.WriteString(genCommandHandler(cmd, options, hasFiles))
	}

	if !hasHandlers {
		return ""
	}

	buf.WriteString("  esac")

	return buf.String()
}

// genCommandHandler generates handler for given command
func genCommandHandler(cmd *usage.Command, options []string, hasFiles bool) string {
	var buf bytes.Buffer

	fmt.Fprintf(&buf, "    %s)\n", quoteShellString(cmd.Name))

	if len(options) != 0 {
		fmt.Fprintf(&buf, "      opts=%s\n", quoteShellString(strings.Join(options, " ")))
	}

	if hasFiles {
		buf.WriteString("      show_files=\"true\"\n")
	}

	buf.WriteString("      ;;\n\n")

	return buf.String()
}

// genCommandsList returns space-separated list of available commands
func genCommandsList(info *usage.Info) string {
	var result []string

	for _, command := range info.Commands {
		result = append(result, command.Name)
	}

	return strings.Join(result, " ")
}

// hasCommandsWithArgs returns true if any command accepts positional arguments
func hasCommandsWithArgs(info *usage.Info) bool {
	for _, cmd := range info.Commands {
		if len(cmd.Args) != 0 {
			return true
		}
	}

	return false
}

// getBoundOptionTokens returns all supported forms of options bound to the
// given command
func getBoundOptionTokens(cmd *usage.Command, info *usage.Info, opts options.Map) []string {
	var options []string
	seen := make(map[string]bool)

	for _, optName := range cmd.BoundOptions {
		opt := info.GetOption(optName)

		if opt == nil || seen[opt.Long] {
			continue
		}

		seen[opt.Long] = true
		options = append(options, getOptionTokens(opt, opts)...)
	}

	return options
}

// genOptionsWithArgsList generates list of options that require an argument
func genOptionsWithArgsList(info *usage.Info, opts options.Map) string {
	return genOptionsByArgType(info, opts, false)
}

// genOptionalOptionsWithArgsList generates list of options that accept an
// optional argument
func genOptionalOptionsWithArgsList(info *usage.Info, opts options.Map) string {
	return genOptionsByArgType(info, opts, true)
}

// genOptionsByArgType generates list of options with required or optional
// argument
func genOptionsByArgType(info *usage.Info, opts options.Map, optional bool) string {
	var result []string

	for _, opt := range info.Options {
		optV := getOptionMapValue(opt, opts)

		if isBoolOption(opt, optV) || isOptionalOptionArg(opt, optV) != optional {
			continue
		}

		result = append(result, getOptionTokens(opt, opts)...)
	}

	return strings.Join(result, " ")
}

// getOptionTokens returns all supported forms of the given option
func getOptionTokens(opt *usage.Option, opts options.Map) []string {
	var tokens []string

	seen := make(map[string]bool)

	add := func(token string) {
		if seen[token] {
			return
		}

		seen[token] = true
		tokens = append(tokens, token)
	}

	add("--" + opt.Long)

	if opt.Short != "" {
		add("-" + opt.Short)
	}

	if opts != nil {
		optV := opts[getOptionFullName(opt)]

		if optV != nil {
			for _, aliasName := range parseOptionList(optV.Alias) {
				long, short := options.ParseOptionName(aliasName)

				if long != "" {
					add("--" + long)
				}

				if short != "" {
					add("-" + short)
				}
			}
		}
	}

	return tokens
}

// hasOptionsWithArgs returns true if any option accepts an argument
func hasOptionsWithArgs(info *usage.Info, opts options.Map) bool {
	for _, opt := range info.Options {
		if !isBoolOption(opt, getOptionMapValue(opt, opts)) {
			return true
		}
	}

	return false
}

// getOptionMapValue returns options metadata for the given option
func getOptionMapValue(opt *usage.Option, opts options.Map) *options.V {
	if opts == nil {
		return nil
	}

	return opts[getOptionFullName(opt)]
}

// isBoolOption returns true if option does not accept argument
func isBoolOption(opt *usage.Option, optV *options.V) bool {
	if optV != nil {
		return optV.Type == options.BOOL
	}

	return opt.Arg == ""
}

// isOptionalOptionArg returns true if option argument is optional
func isOptionalOptionArg(opt *usage.Option, optV *options.V) bool {
	if optV != nil && optV.Type == options.MIXED {
		return true
	}

	return strings.HasPrefix(opt.Arg, "?")
}

// ////////////////////////////////////////////////////////////////////////////////// //

// optionRef holds short and long forms of option
type optionRef struct {
	long  string
	short string
}

// getOptionFullName returns combined option name
func getOptionFullName(opt *usage.Option) string {
	if opt.Short != "" {
		return opt.Short + ":" + opt.Long
	}

	return opt.Long
}

// parseOptionList parses option list from options map value
func parseOptionList(list any) []string {
	switch t := list.(type) {
	case string:
		return strings.Split(t, options.MergeSymbol)
	case []string:
		return t
	default:
		return nil
	}
}

// dedupeOptionRefs removes duplicate option references
func dedupeOptionRefs(refs []optionRef) []optionRef {
	var result []optionRef

	seen := make(map[string]bool)

	for _, ref := range refs {
		if seen[ref.long] {
			continue
		}

		seen[ref.long] = true
		result = append(result, ref)
	}

	return result
}

// getConflictData returns option definitions and symmetric conflict map
func getConflictData(opts options.Map) (map[string][]optionRef, map[string][]optionRef) {
	if len(opts) == 0 {
		return nil, nil
	}

	names := make([]string, 0, len(opts))

	for name := range opts {
		names = append(names, name)
	}

	sortutil.StringsNatural(names)

	defs := make(map[string][]optionRef)
	lookup := make(map[string]string)

	for _, name := range names {
		long, short := options.ParseOptionName(name)

		if long == "" {
			continue
		}

		refs := []optionRef{{long: long, short: short}}
		opt := opts[name]

		if opt != nil {
			for _, aliasName := range parseOptionList(opt.Alias) {
				aliasLong, aliasShort := options.ParseOptionName(aliasName)

				if aliasLong != "" {
					refs = append(refs, optionRef{long: aliasLong, short: aliasShort})
				}
			}
		}

		refs = dedupeOptionRefs(refs)
		defs[long] = refs

		for _, ref := range refs {
			lookup[ref.long] = long
		}
	}

	result := make(map[string][]optionRef)
	seen := make(map[string]map[string]bool)

	add := func(fromLong string, refs []optionRef) {
		if fromLong == "" {
			return
		}

		for _, ref := range refs {
			if ref.long == "" || ref.long == fromLong {
				continue
			}

			if seen[fromLong] == nil {
				seen[fromLong] = make(map[string]bool)
			}

			if seen[fromLong][ref.long] {
				continue
			}

			seen[fromLong][ref.long] = true
			result[fromLong] = append(result[fromLong], ref)
		}
	}

	for _, name := range names {
		opt := opts[name]

		if opt == nil {
			continue
		}

		sourceLong, sourceShort := options.ParseOptionName(name)
		sourceRefs := defs[sourceLong]

		if len(sourceRefs) == 0 {
			sourceRefs = []optionRef{{long: sourceLong, short: sourceShort}}
		}

		for _, conflictName := range parseOptionList(opt.Conflicts) {
			long, short := options.ParseOptionName(conflictName)

			if long == "" {
				continue
			}

			targetLong := lookup[long]

			if targetLong == "" {
				targetLong = long
			}

			if targetLong == sourceLong {
				continue
			}

			targetRefs := defs[targetLong]

			if len(targetRefs) == 0 {
				targetRefs = []optionRef{{long: long, short: short}}
			}

			add(sourceLong, targetRefs)
			add(targetLong, sourceRefs)
		}
	}

	for long := range result {
		sort.Slice(result[long], func(i, j int) bool {
			return sortutil.NaturalLess(result[long][i].long, result[long][j].long)
		})
	}

	return defs, result
}

// optionRefTokens returns all tokens for given option references
func optionRefTokens(refs []optionRef) []string {
	var tokens []string

	seen := make(map[string]bool)

	add := func(token string) {
		if seen[token] {
			return
		}

		seen[token] = true
		tokens = append(tokens, token)
	}

	for _, ref := range refs {
		if ref.long != "" {
			add("--" + ref.long)
		}

		if ref.short != "" {
			add("-" + ref.short)
		}
	}

	return tokens
}

// genConflictsHandler generates runtime conflict filtering code
func genConflictsHandler(defs, conflicts map[string][]optionRef, safeName string) string {
	if len(conflicts) == 0 {
		return ""
	}

	names := make([]string, 0, len(conflicts))

	for name := range conflicts {
		names = append(names, name)
	}

	sortutil.StringsNatural(names)

	var lines []string

	for _, name := range names {
		sourceTokens := optionRefTokens(defs[name])
		targetTokens := optionRefTokens(conflicts[name])

		if len(sourceTokens) == 0 || len(targetTokens) == 0 {
			continue
		}

		lines = append(lines, fmt.Sprintf(
			"  opts=$(_%s_filter_conflicts \"$opts\" \"$used_opts\" %s %s)",
			safeName,
			quoteShellString(strings.Join(sourceTokens, " ")),
			quoteShellString(strings.Join(targetTokens, " ")),
		))
	}

	if len(lines) == 0 {
		return ""
	}

	return strings.Join(lines, "\n")
}

// genConflictsFunc generates runtime conflict filtering function
func genConflictsFunc(conflicts map[string][]optionRef, safeName string) string {
	if len(conflicts) == 0 {
		return ""
	}

	return fmt.Sprintf(`
_%s_filter_conflicts() {
  local opts="$1"
  local used="$2"
  local source="$3"
  local remove="$4"
  local token result=""

  for token in $source ; do
    if [[ " $used " == *" $token "* ]] ; then
      for token in $opts ; do
        [[ " $remove " == *" $token "* ]] || result+=" $token"
      done

      printf '%%s' "${result# }"
      return 0
    fi
  done

  printf '%%s' "$opts"
}
`, safeName)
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
