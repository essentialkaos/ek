// Package fish provides methods for generating fish completion
package fish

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

	"github.com/essentialkaos/ek/v14/fmtc"
	"github.com/essentialkaos/ek/v14/usage"
)

// ////////////////////////////////////////////////////////////////////////////////// //

const _FISH_TEMPLATE = `# Completion for {{COMPNAME}}
# This completion is automatically generated

function __fish_{{COMPNAME_SAFE}}_get_command
  set -l cmd (commandline -opc)

  if test (count $cmd) -gt 0
    set -e cmd[1]
  end

  set -l commands {{COMMAND_NAMES}}
  set -l arg_opts {{OPTION_ARG_TOKENS}}
  set -l skip_next
  set -l end_opts

  for token in $cmd
    if test -n "$skip_next"
      set -e skip_next
      continue
    end

    if test -z "$end_opts"
      if test "$token" = "--"
        set end_opts "true"
        continue
      end

      if string match -q -- '-*' "$token"
        if not string match -q -- '*=*' "$token"
          if contains -- "$token" $arg_opts
            set skip_next "true"
          end
        end
        continue
      end
    end

    if contains -- "$token" $commands
      printf '%s\n' "$token"
      return 0
    end

    return 1
  end

  return 1
end

function __fish_{{COMPNAME_SAFE}}_get_arg_count
  set -l cmd (commandline -opc)

  if test (count $cmd) -gt 0
    set -e cmd[1]
  end

  set -l commands {{COMMAND_NAMES}}
  set -l arg_opts {{OPTION_ARG_TOKENS}}
  set -l skip_next
  set -l end_opts
  set -l command_found
  set -l args

  if test (count $commands) -eq 0
    set command_found "true"
  end

  for token in $cmd
    if test -n "$skip_next"
      set -e skip_next
      continue
    end

    if test -z "$end_opts"
      if test "$token" = "--"
        set end_opts "true"
        continue
      end

      if string match -q -- '-*' "$token"
        if not string match -q -- '*=*' "$token"
          if contains -- "$token" $arg_opts
            set skip_next "true"
          end
        end
        continue
      end
    end

    if test -n "$command_found"
      set -a args "$token"
    else if contains -- "$token" $commands
      set command_found "true"
    end
  end

  printf '%s\n' (count $args)
end

function __fish_{{COMPNAME_SAFE}}_no_command
  set -l cmd (__fish_{{COMPNAME_SAFE}}_get_command)
  test -z "$cmd"
end

function __fish_{{COMPNAME_SAFE}}_using_command
  set -l cmd (__fish_{{COMPNAME_SAFE}}_get_command)

  if test -z "$cmd"
    return 1
  end

  contains -- "$cmd" $argv
end

{{FILES_FUNC}}{{GLOBAL_OPTS}}
{{COMMANDS}}`

// ////////////////////////////////////////////////////////////////////////////////// //

// ////////////////////////////////////////////////////////////////////////////////// //

// Generate generates fish completion code. Optional fileExt arguments define
// file extensions accepted as positional arguments and option values. If
// multiple extensions are given, files matching any of them are offered.
func Generate(info *usage.Info, name string, fileExt ...string) string {
	result := _FISH_TEMPLATE

	result = strings.ReplaceAll(result, "{{COMMAND_NAMES}}", genCommandNames(info))
	result = strings.ReplaceAll(result, "{{OPTION_ARG_TOKENS}}", genOptionArgTokens(info))
	result = strings.ReplaceAll(result, "{{FILES_FUNC}}", genFilesFunc(fileExt))
	result = strings.ReplaceAll(result, "{{GLOBAL_OPTS}}", genGlobalOptionCompletion(info, name, fileExt))
	result = strings.ReplaceAll(result, "{{COMMANDS}}", genCommandsCompletion(info, name, fileExt))
	result = strings.ReplaceAll(result, "{{COMPNAME}}", sanitizeComment(name))
	result = strings.ReplaceAll(result, "{{COMPNAME_SAFE}}", sanitizeIdentifier(name))

	return result
}

// ////////////////////////////////////////////////////////////////////////////////// //

// genOptionArgTokens returns quoted option tokens requiring argument
func genOptionArgTokens(info *usage.Info) string {
	var tokens []string

	seen := make(map[string]bool)

	add := func(token string) {
		if seen[token] {
			return
		}

		seen[token] = true
		tokens = append(tokens, quoteFishString(token))
	}

	for _, opt := range info.Options {
		if opt.Arg == "" || strings.HasPrefix(opt.Arg, "?") {
			continue
		}

		add("--" + opt.Long)

		if opt.Short != "" {
			add("-" + opt.Short)
		}
	}

	return strings.Join(tokens, " ")
}

// genCommandNames returns quoted names of supported commands
func genCommandNames(info *usage.Info) string {
	var names []string

	for _, cmd := range info.Commands {
		names = append(names, quoteFishString(cmd.Name))
	}

	return strings.Join(names, " ")
}

// genFilePatterns returns quoted file patterns for given extensions
func genFilePatterns(fileExt []string) []string {
	var patterns []string

	for _, ext := range fileExt {
		if ext != "" {
			patterns = append(patterns, quoteFishString("*."+ext))
		}
	}

	return patterns
}

// genFilesFunc generates helper function for file completion with extensions
func genFilesFunc(fileExt []string) string {
	patterns := genFilePatterns(fileExt)

	if len(patterns) == 0 {
		return ""
	}

	filesFuncTemplate := `
function __fish_{{COMPNAME_SAFE}}_files
  set -l comp (commandline -ct | string replace -r -- '^-[^=]*=' '')
  set -l files (complete -C "'' $comp")
  set -l patterns {{PATTERNS}}

  for file in $files
    if string match -q -- '*/' "$file"
      printf '%s\n' "$file"
      continue
    end

    for pattern in $patterns
      if string match -q -i -- "$pattern" "$file"
        printf '%s\n' "$file"
        break
      end
    end
  end
end
`

	return strings.ReplaceAll(filesFuncTemplate, "{{PATTERNS}}", strings.Join(patterns, " "))
}

// genFilesSpec generates completion specification for file arguments
func genFilesSpec(args []string, cmd *usage.Command, name string, fileExt []string) string {
	if len(args) == 0 {
		return ""
	}

	condition := "__fish_{{COMPNAME_SAFE}}_no_command"

	if cmd != nil {
		condition = "__fish_{{COMPNAME_SAFE}}_using_command " + escapeFishWord(cmd.Name)
	}

	if !hasRestArg(args) {
		condition += fmt.Sprintf("; and test (__fish_{{COMPNAME_SAFE}}_get_arg_count) -lt %d", len(args))
	}

	var buf strings.Builder

	fmt.Fprintf(&buf, "complete -c %s -n %s ", quoteFishArg(name), quoteFishString(condition))

	if len(genFilePatterns(fileExt)) != 0 {
		fmt.Fprintf(&buf, "-f -a %s\n", quoteFishString("(__fish_{{COMPNAME_SAFE}}_files)"))
	} else {
		buf.WriteString("-F\n")
	}

	return buf.String()
}

// hasRestArg returns true if argument list has rest argument marker
func hasRestArg(args []string) bool {
	for _, arg := range args {
		arg = strings.TrimPrefix(arg, "?")

		if strings.HasSuffix(arg, "…") || strings.HasSuffix(arg, "...") {
			return true
		}
	}

	return false
}

// quoteFishString returns a single-quoted fish string
func quoteFishString(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `'`, `\'`)

	return "'" + s + "'"
}

// quoteFishArg returns fish argument quoted only if needed
func quoteFishArg(s string) string {
	if isFishWordSafeString(s) {
		return s
	}

	return quoteFishString(s)
}

// escapeFishWord escapes string for use as fish word or completion candidate
func escapeFishWord(s string) string {
	var result strings.Builder

	for _, r := range s {
		if !isFishWordSafe(r) {
			result.WriteRune('\\')
		}

		result.WriteRune(r)
	}

	return result.String()
}

// isFishWordSafeString returns true if string does not need escaping
func isFishWordSafeString(s string) bool {
	if s == "" {
		return false
	}

	for _, r := range s {
		if !isFishWordSafe(r) {
			return false
		}
	}

	return true
}

// isFishWordSafe returns true if rune is safe in unquoted fish word
func isFishWordSafe(r rune) bool {
	switch {
	case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		return true
	case strings.ContainsRune("_-./:+@%,", r):
		return true
	default:
		return false
	}
}

// sanitizeIdentifier replaces characters invalid in fish function name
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

// sanitizeComment replaces line breaks to avoid code injection in comments
func sanitizeComment(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' {
			return ' '
		}

		return r
	}, s)
}

// cleanDescription removes formatting tags and control characters
func cleanDescription(s string) string {
	s = fmtc.Clean(s)

	return strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || r == '\t' {
			return ' '
		}

		if r < 0x20 || r == 0x7f {
			return -1
		}

		return r
	}, s)
}

// ////////////////////////////////////////////////////////////////////////////////// //

// genGlobalOptionCompletion generates completion for global options
func genGlobalOptionCompletion(info *usage.Info, name string, fileExt []string) string {
	var buf bytes.Buffer

	fmt.Fprintf(&buf, "complete -f -c %s\n", quoteFishArg(name))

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

		buf.WriteString(genOptionCompletion(opt, name, "", fileExt))
	}

	if len(info.Commands) == 0 {
		buf.WriteString(genFilesSpec(info.Args, nil, name, fileExt))
	}

	return buf.String()
}

// genCommandsCompletion generates completion for all commands
func genCommandsCompletion(info *usage.Info, name string, fileExt []string) string {
	if len(info.Commands) == 0 {
		return ""
	}

	var buf bytes.Buffer

	for _, cmd := range info.Commands {
		buf.WriteString(genCommandCompletion(cmd, name))

		args := cmd.Args

		if len(args) == 0 {
			args = info.Args
		}

		for _, optName := range cmd.BoundOptions {
			opt := info.GetOption(optName)

			if opt == nil {
				buf.WriteRune('\n')
				continue
			}

			buf.WriteString(genOptionCompletion(opt, name, cmd.Name, fileExt))
		}

		if len(args) != 0 {
			buf.WriteString(genFilesSpec(args, cmd, name, fileExt))
		}

		buf.WriteRune('\n')
	}

	return buf.String()
}

// genOptionCompletion generates completion for option
func genOptionCompletion(opt *usage.Option, name, cmd string, fileExt []string) string {
	var buf bytes.Buffer

	condition := "__fish_{{COMPNAME_SAFE}}_no_command"

	if cmd != "" {
		condition = "__fish_{{COMPNAME_SAFE}}_using_command " + escapeFishWord(cmd)
	}

	hasArg := opt.Arg != ""
	isOptionalArg := strings.HasPrefix(opt.Arg, "?")

	buf.WriteString("complete")

	if !hasArg {
		buf.WriteString(" -f")
	}

	fmt.Fprintf(&buf, " -n %s ", quoteFishString(condition))
	fmt.Fprintf(&buf, "-c %s ", quoteFishArg(name))
	fmt.Fprintf(&buf, "-l %s ", quoteFishArg(opt.Long))

	if opt.Short != "" {
		if len(opt.Short) == 1 {
			fmt.Fprintf(&buf, "-s %s ", quoteFishArg(opt.Short))
		} else {
			fmt.Fprintf(&buf, "-o %s ", quoteFishArg(opt.Short))
		}
	}

	if hasArg && !isOptionalArg {
		fmt.Fprintf(&buf, "-r ")
	}

	if hasArg {
		if len(genFilePatterns(fileExt)) != 0 {
			fmt.Fprintf(&buf, "-f -a %s ", quoteFishString("(__fish_{{COMPNAME_SAFE}}_files)"))
		} else {
			fmt.Fprintf(&buf, "-F ")
		}
	}

	fmt.Fprintf(&buf, "-d %s\n", quoteFishString(cleanDescription(opt.Desc)))

	return buf.String()
}

// genCommandCompletion generates completion for command
func genCommandCompletion(cmd *usage.Command, name string) string {
	var buf bytes.Buffer

	fmt.Fprintf(&buf, "complete -f -n %s ", quoteFishString("__fish_{{COMPNAME_SAFE}}_no_command"))
	fmt.Fprintf(&buf, "-c %s ", quoteFishArg(name))
	fmt.Fprintf(&buf, "-a %s ", quoteFishString(escapeFishWord(cmd.Name)))
	fmt.Fprintf(&buf, "-d %s\n", quoteFishString(cleanDescription(cmd.Desc)))

	return buf.String()
}
