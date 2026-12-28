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

    printf '%s\n' "$token"
    return 0
  end

  return 1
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

{{GLOBAL_OPTS}}
{{COMMANDS}}`

// ////////////////////////////////////////////////////////////////////////////////// //

// Generate generates fish completion code
func Generate(info *usage.Info, name string) string {
	result := _FISH_TEMPLATE

	result = strings.ReplaceAll(result, "{{OPTION_ARG_TOKENS}}", genOptionArgTokens(info))
	result = strings.ReplaceAll(result, "{{GLOBAL_OPTS}}", genGlobalOptionCompletion(info, name))
	result = strings.ReplaceAll(result, "{{COMMANDS}}", genCommandsCompletion(info, name))
	result = strings.ReplaceAll(result, "{{COMPNAME}}", name)

	nameSafe := strings.ReplaceAll(name, "-", "_")

	result = strings.ReplaceAll(result, "{{COMPNAME_SAFE}}", nameSafe)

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

// quoteFishString returns a single-quoted fish string
func quoteFishString(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `'`, `\'`)

	return "'" + s + "'"
}

// ////////////////////////////////////////////////////////////////////////////////// //

// genGlobalOptionCompletion generates completion for global options
func genGlobalOptionCompletion(info *usage.Info, name string) string {
	var buf bytes.Buffer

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

		buf.WriteString(genOptionCompletion(opt, name, ""))
	}

	return buf.String()
}

// genCommandsCompletion generates completion for all commands
func genCommandsCompletion(info *usage.Info, name string) string {
	if len(info.Commands) == 0 {
		return ""
	}

	var buf bytes.Buffer

	for _, cmd := range info.Commands {
		buf.WriteString(genCommandCompletion(cmd, name))

		if len(cmd.BoundOptions) == 0 {
			buf.WriteRune('\n')
			continue
		}

		for _, optName := range cmd.BoundOptions {
			opt := info.GetOption(optName)

			if opt == nil {
				buf.WriteRune('\n')
				continue
			}

			buf.WriteString(genOptionCompletion(opt, name, cmd.Name))
		}

		buf.WriteRune('\n')
	}

	return buf.String()
}

// genOptionCompletion generates completion for option
func genOptionCompletion(opt *usage.Option, name, cmd string) string {
	var buf bytes.Buffer

	if cmd == "" {
		buf.WriteString("complete -f -n '__fish_{{COMPNAME_SAFE}}_no_command' ")
	} else {
		fmt.Fprintf(&buf, "complete -f -n '__fish_{{COMPNAME_SAFE}}_using_command %s' ", cmd)
	}

	fmt.Fprintf(&buf, "-c %s ", name)
	fmt.Fprintf(&buf, "-l %s ", opt.Long)

	if opt.Short != "" {
		fmt.Fprintf(&buf, "-s %s ", opt.Short)
	}

	fmt.Fprintf(&buf, "-d '%s'\n", fmtc.Clean(opt.Desc))

	return buf.String()
}

// genCommandCompletion generates completion for command
func genCommandCompletion(cmd *usage.Command, name string) string {
	var buf bytes.Buffer

	buf.WriteString("complete -f -n '__fish_{{COMPNAME_SAFE}}_no_command' ")

	fmt.Fprintf(&buf, "-c %s ", name)
	fmt.Fprintf(&buf, "-a '%s' ", cmd.Name)
	fmt.Fprintf(&buf, "-d '%s'\n", fmtc.Clean(cmd.Desc))

	return buf.String()
}
