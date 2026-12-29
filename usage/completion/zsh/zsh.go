// Package zsh provides methods for generating zsh completion
package zsh

// ////////////////////////////////////////////////////////////////////////////////// //
//                                                                                    //
//                         Copyright (c) 2026 ESSENTIAL KAOS                          //
//      Apache License, Version 2.0 <https://www.apache.org/licenses/LICENSE-2.0>     //
//                                                                                    //
// ////////////////////////////////////////////////////////////////////////////////// //

import (
	"fmt"
	"sort"
	"strings"

	"github.com/essentialkaos/ek/v14/fmtc"
	"github.com/essentialkaos/ek/v14/options"
	"github.com/essentialkaos/ek/v14/sortutil"
	"github.com/essentialkaos/ek/v14/usage"
)

// ////////////////////////////////////////////////////////////////////////////////// //

// _ZSH_TEMPLATE is zsh completion template
const _ZSH_TEMPLATE = `#compdef {{COMPNAME}}

# This completion is automatically generated

_{{COMPNAME_SAFE}}() {
  local ret=1
  local -a context line state state_descr
  local -A opt_args

  _arguments -S \
{{GLOBAL_ARGS}}
{{COMMANDS_HANDLERS}}
  return ret
}
{{COMMANDS_FUNC}}
_{{COMPNAME_SAFE}} "$@"
`

// ////////////////////////////////////////////////////////////////////////////////// //

// Generate generates zsh completion code. Optional fileExt arguments define
// file extensions (or glob patterns for extensions) accepted as positional
// arguments and option values. If multiple extensions are given, files
// matching any of them are offered.
func Generate(info *usage.Info, opts options.Map, name string, fileExt ...string) string {
	fileGlob := buildFileGlob(fileExt)

	result := _ZSH_TEMPLATE

	result = strings.ReplaceAll(result, "{{GLOBAL_ARGS}}", genGlobalOptionList(info, opts, fileGlob))
	result = strings.ReplaceAll(result, "{{COMMANDS_HANDLERS}}", genCommandsHandlers(info, opts, fileGlob))
	result = strings.ReplaceAll(result, "{{COMMANDS_FUNC}}", genCommandsFunc(info))
	result = strings.ReplaceAll(result, "{{COMPNAME}}", sanitizeCompdefName(name))

	nameSafe := sanitizeIdentifier(name)

	result = strings.ReplaceAll(result, "{{COMPNAME_SAFE}}", nameSafe)

	return result
}

// ////////////////////////////////////////////////////////////////////////////////// //

// buildFileGlob returns file glob pattern for given file extensions
func buildFileGlob(fileExt []string) string {
	var exts []string
	var globs []string

	for _, ext := range fileExt {
		if ext == "" {
			continue
		}

		if strings.HasPrefix(ext, "*") || strings.Contains(ext, "/") {
			globs = append(globs, ext)
		} else {
			exts = append(exts, ext)
		}
	}

	var parts []string

	switch len(exts) {
	case 0:
	case 1:
		parts = append(parts, "*.(#i)"+exts[0])
	default:
		parts = append(parts, "*.(#i)("+strings.Join(exts, "|")+")")
	}

	switch len(globs) {
	case 0:
	case 1:
		parts = append(parts, globs[0])
	default:
		parts = append(parts, "("+strings.Join(globs, "|")+")")
	}

	switch len(parts) {
	case 0:
		return ""
	case 1:
		return parts[0]
	default:
		return "(" + strings.Join(parts, "|") + ")"
	}
}

// genFilesSpec generates positional argument specification for showing files
func genFilesSpec(info *usage.Info, fileGlob string) string {
	return genFilesSpecForArgs(info.Args, fileGlob)
}

// genFilesSpecForArgs generates positional argument specifications for given
// argument placeholders
func genFilesSpecForArgs(args []string, fileGlob string) string {
	action := escapeSpecArg(genFilesAction(fileGlob))

	var specs []string

	for index, arg := range args {
		optional := strings.HasPrefix(arg, "?")
		arg = strings.TrimPrefix(arg, "?")

		isRest := strings.HasSuffix(arg, "…") || strings.HasSuffix(arg, "...")
		message := escapeSpecArg(arg)

		if message == "" {
			message = " "
		}

		var spec string

		switch {
		case isRest:
			spec = fmt.Sprintf("*:%s:%s", message, action)
		case optional:
			spec = fmt.Sprintf("%d::%s:%s", index+1, message, action)
		default:
			spec = fmt.Sprintf("%d:%s:%s", index+1, message, action)
		}

		specs = append(specs, quoteZshString(spec))

		if isRest {
			break
		}
	}

	return strings.Join(specs, " ")
}

// genCommandFilesSpec generates positional argument specification for command
func genCommandFilesSpec(cmd *usage.Command, info *usage.Info, fileGlob string) string {
	if len(cmd.Args) != 0 {
		return genFilesSpecForArgs(cmd.Args, fileGlob)
	}

	return genFilesSpec(info, fileGlob)
}

// genFilesAction generates action for showing files
func genFilesAction(fileGlob string) string {
	if fileGlob != "" {
		return `_files -g "` + escapeDoubleQuoted(fileGlob) + `"`
	}

	return "_files"
}

// genGlobalOptionList generates list with global options
func genGlobalOptionList(info *usage.Info, opts options.Map, fileGlob string) string {
	var result string

	nonGlobalOptions := make(map[string]bool)

	for _, cmd := range info.Commands {
		for _, opt := range getBoundOptions(cmd, info, opts) {
			nonGlobalOptions[opt.Long] = true
		}
	}

	conflicts := getConflictMap(opts)

	for _, opt := range info.Options {
		if nonGlobalOptions[opt.Long] {
			continue
		}

		result += genOptionDesc(opt, opts, 4, fileGlob, conflicts)
	}

	filesSpec := genFilesSpec(info, fileGlob)

	if len(info.Commands) != 0 {
		result += "    '1: :_{{COMPNAME_SAFE}}_cmds' \\\n"

		if isCommandHandlersRequired(info, opts) || filesSpec != "" {
			result += "    '*:: :->cmd_args' \\\n"
		}
	} else if filesSpec != "" {
		result += "    " + filesSpec + " \\\n"
	}

	if result == "" {
		result = "    '*: :' \\\n"
	}

	return finishArgumentSpecs(result)
}

// finishArgumentSpecs finishes _arguments specification list with return code
func finishArgumentSpecs(specs string) string {
	return strings.TrimSuffix(specs, " \\\n") + " && ret=0"
}

// genOptionDesc generates description for some option
func genOptionDesc(opt *usage.Option, opts options.Map, prefixSize int, fileGlob string, conflicts map[string][]optionRef) string {
	result := strings.Repeat(" ", prefixSize)

	var isMergeable bool
	optV := getOptionMapValue(opt, opts)

	isBool := isBoolOption(opt, optV)

	if optV != nil {
		isMergeable = optV.Mergeable
	}

	optionNames := getOptionNames(opt, optV)

	if len(optionNames) == 0 {
		return ""
	}

	var exclusionParts []string

	if !isMergeable {
		for _, ref := range optionNames {
			exclusionParts = appendOptionRef(exclusionParts, ref.short, ref.long)
		}
	}

	if conflicts != nil {
		for _, ref := range conflicts[opt.Long] {
			exclusionParts = appendOptionRef(exclusionParts, ref.short, ref.long)
		}
	}

	if len(exclusionParts) != 0 {
		result += quoteZshString("(" + strings.Join(exclusionParts, " ") + ")")
	}

	var specNames []string

	for _, ref := range optionNames {
		if ref.short != "" {
			name := "-" + ref.short

			if !isBool {
				name += "="
			}

			specNames = appendUnique(specNames, name)
		}

		if ref.long != "" {
			name := "--" + ref.long

			if !isBool {
				name += "="
			}

			specNames = appendUnique(specNames, name)
		}
	}

	switch {
	case len(specNames) == 1:
		result += specNames[0]
	case len(specNames) > 1:
		result += "{" + strings.Join(specNames, ",") + "}"
	}

	spec := fmt.Sprintf("[%s]", escapeSpecDescription(opt.Desc))

	if !isBool {
		argSep := ":"

		if isOptionalOptionArg(opt, optV) {
			argSep = "::"
		}

		spec += fmt.Sprintf(
			"%s%s:%s",
			argSep,
			escapeSpecArg(getOptionArgMessage(opt)),
			escapeSpecArg(genFilesAction(fileGlob)),
		)
	}

	result += quoteZshString(spec)
	result += " \\\n"

	return result
}

// isBoolOption returns true if option does not accept an argument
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

// getOptionArgMessage returns option argument placeholder for completion
func getOptionArgMessage(opt *usage.Option) string {
	arg := strings.TrimPrefix(opt.Arg, "?")

	if arg == "" {
		return " "
	}

	return arg
}

// genCommandsHandlers generates handlers for commands
func genCommandsHandlers(info *usage.Info, opts options.Map, fileGlob string) string {
	filesSpec := genFilesSpec(info, fileGlob)

	if !isCommandHandlersRequired(info, opts) && filesSpec == "" {
		return ""
	}

	conflicts := getConflictMap(opts)

	result := "\n  if [[ $state == cmd_args ]]; then\n"
	result += "    case $words[1] in\n"

	for _, cmd := range info.Commands {
		hasBoundOptions := len(getBoundOptions(cmd, info, opts)) != 0
		hasArgs := len(cmd.Args) != 0

		if !hasBoundOptions && !hasArgs {
			continue
		}

		result += genCommandHandler(cmd, info, opts, fileGlob, conflicts)
	}

	if filesSpec != "" {
		result += genDefaultCommandHandler(filesSpec)
	}

	result += "    esac\n"
	result += "    return ret\n"
	result += "  fi\n"

	return result
}

// genCommandHandler generates handler for given command
func genCommandHandler(cmd *usage.Command, info *usage.Info, opts options.Map, fileGlob string, conflicts map[string][]optionRef) string {
	filesSpec := genCommandFilesSpec(cmd, info, fileGlob)

	result := fmt.Sprintf("      %s)\n", quoteZshString(cmd.Name))
	result += "        _arguments -S \\\n"

	var specs string

	for _, opt := range getBoundOptions(cmd, info, opts) {
		specs += genOptionDesc(opt, opts, 10, fileGlob, conflicts)
	}

	if filesSpec != "" {
		specs += "          " + filesSpec + " \\\n"
	}

	result += finishArgumentSpecs(specs) + "\n"
	result += "        ;;\n"

	return result
}

// genDefaultCommandHandler generates default handler for commands without
// bound options
func genDefaultCommandHandler(filesSpec string) string {
	result := "      *)\n"
	result += "        _arguments -S \\\n"
	result += "          " + filesSpec + " && ret=0\n"
	result += "        ;;\n"

	return result
}

// genCommandsFunc generates function which generates list with all supported commands
func genCommandsFunc(info *usage.Info) string {
	if len(info.Commands) == 0 {
		return ""
	}

	result := "\n_{{COMPNAME_SAFE}}_cmds() {\n"
	result += "  local -a commands\n"
	result += "  commands=(\n"

	for _, cmd := range info.Commands {
		entry := escapeDescribeName(cmd.Name) + ":" + escapeDescribeDescription(cmd.Desc)
		result += "    " + quoteZshString(entry) + "\n"
	}

	result += "  )\n"
	result += "  _describe 'command' commands\n"
	result += "}\n"

	return result
}

// optionRef holds short and long forms of option
type optionRef struct {
	long  string
	short string
}

// getOptionNames returns all valid short/long names for option including
// aliases
func getOptionNames(opt *usage.Option, optV *options.V) []optionRef {
	var refs []optionRef

	refs = appendValidOptionRef(refs, opt.Long, opt.Short)

	if optV != nil {
		for _, aliasName := range parseOptionList(optV.Alias) {
			long, short := options.ParseOptionName(aliasName)
			refs = appendValidOptionRef(refs, long, short)
		}
	}

	return dedupeOptionRefs(refs)
}

// appendValidOptionRef appends option reference if its names are valid
func appendValidOptionRef(refs []optionRef, long, short string) []optionRef {
	if options.ValidateOptionName(long, short) != nil {
		return refs
	}

	return append(refs, optionRef{long: long, short: short})
}

// dedupeOptionRefs removes duplicate option references
func dedupeOptionRefs(refs []optionRef) []optionRef {
	var result []optionRef

	seen := make(map[optionRef]bool)

	for _, ref := range refs {
		if seen[ref] {
			continue
		}

		seen[ref] = true
		result = append(result, ref)
	}

	return result
}

// getConflictMap returns symmetric map of conflicting options
func getConflictMap(opts options.Map) map[string][]optionRef {
	if len(opts) == 0 {
		return nil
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
		refs := appendValidOptionRef(nil, long, short)

		if len(refs) == 0 {
			continue
		}

		opt := opts[name]

		if opt != nil {
			for _, aliasName := range parseOptionList(opt.Alias) {
				aliasLong, aliasShort := options.ParseOptionName(aliasName)
				refs = appendValidOptionRef(refs, aliasLong, aliasShort)
			}
		}

		refs = dedupeOptionRefs(refs)
		defs[long] = refs

		for _, ref := range refs {
			lookup[ref.long] = long
		}
	}

	result := make(map[string][]optionRef)
	seen := make(map[string]map[optionRef]bool)

	add := func(fromLong string, refs []optionRef) {
		if fromLong == "" {
			return
		}

		for _, ref := range refs {
			if ref.long == "" || ref.long == fromLong {
				continue
			}

			if seen[fromLong] == nil {
				seen[fromLong] = make(map[optionRef]bool)
			}

			if seen[fromLong][ref] {
				continue
			}

			seen[fromLong][ref] = true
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
			sourceRefs = appendValidOptionRef(nil, sourceLong, sourceShort)
		}

		if len(sourceRefs) == 0 {
			continue
		}

		for _, conflictName := range parseOptionList(opt.Conflicts) {
			long, short := options.ParseOptionName(conflictName)
			conflictRefs := appendValidOptionRef(nil, long, short)

			if len(conflictRefs) == 0 {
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
				targetRefs = conflictRefs
			}

			add(sourceLong, targetRefs)
			add(targetLong, sourceRefs)
		}
	}

	for long := range result {
		sort.Slice(result[long], func(i, j int) bool {
			left, right := result[long][i], result[long][j]

			if left.long == right.long {
				return left.short < right.short
			}

			return sortutil.NaturalLess(left.long, right.long)
		})
	}

	return result
}

// parseOptionList parses option list from options map value
func parseOptionList(opts any) []string {
	switch t := opts.(type) {
	case string:
		return strings.Split(t, options.MergeSymbol)
	case []string:
		return t
	default:
		return nil
	}
}

// appendOptionRef appends option tokens to exclusion list
func appendOptionRef(parts []string, short, long string) []string {
	if short != "" {
		parts = appendUnique(parts, "-"+short)
	}

	if long != "" {
		parts = appendUnique(parts, "--"+long)
	}

	return parts
}

// appendUnique appends string to slice if it is not already present
func appendUnique(parts []string, value string) []string {
	for _, part := range parts {
		if part == value {
			return parts
		}
	}

	return append(parts, value)
}

// isCommandHandlersRequired returns true if commands need dedicated handlers
func isCommandHandlersRequired(info *usage.Info, opts options.Map) bool {
	for _, cmd := range info.Commands {
		if len(getBoundOptions(cmd, info, opts)) != 0 || len(cmd.Args) != 0 {
			return true
		}
	}

	return false
}

// getBoundOptions returns resolved and deduplicated options bound to command
func getBoundOptions(cmd *usage.Command, info *usage.Info, opts options.Map) []*usage.Option {
	var result []*usage.Option

	seen := make(map[string]bool)

	for _, optName := range cmd.BoundOptions {
		opt := resolveBoundOption(optName, info, opts)

		if opt == nil || seen[opt.Long] {
			continue
		}

		seen[opt.Long] = true
		result = append(result, opt)
	}

	return result
}

// resolveBoundOption returns usage option for the given bound option name,
// resolving aliases from options map
func resolveBoundOption(name string, info *usage.Info, opts options.Map) *usage.Option {
	if opt := info.GetOption(name); opt != nil {
		return opt
	}

	if opts == nil {
		return nil
	}

	for mapName := range opts {
		optV := opts[mapName]

		if optV == nil {
			continue
		}

		primaryLong, _ := options.ParseOptionName(mapName)

		for _, aliasName := range parseOptionList(optV.Alias) {
			aliasLong, _ := options.ParseOptionName(aliasName)

			if aliasLong == name {
				return info.GetOption(primaryLong)
			}
		}
	}

	return nil
}

// getOptionMapValue returns options metadata for the given option
func getOptionMapValue(opt *usage.Option, opts options.Map) *options.V {
	if opts == nil {
		return nil
	}

	if optV := opts[getOptionFullName(opt)]; optV != nil {
		return optV
	}

	return opts[opt.Long]
}

// getOptionFullName generates combined option name
func getOptionFullName(opt *usage.Option) string {
	if opt.Short != "" {
		return opt.Short + ":" + opt.Long
	}

	return opt.Long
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

// sanitizeCompdefName replaces whitespace and control characters in compdef name
func sanitizeCompdefName(s string) string {
	return strings.Map(func(r rune) rune {
		if r <= ' ' || r == 0x7f {
			return '_'
		}

		return r
	}, s)
}

// quoteZshString returns a single-quoted zsh literal
func quoteZshString(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// escapeDoubleQuoted escapes special characters for double-quoted zsh strings
func escapeDoubleQuoted(s string) string {
	return strings.NewReplacer(
		`\`, `\\`,
		`"`, `\"`,
		`$`, `\$`,
		"`", "\\`",
	).Replace(s)
}

// cleanDescription removes formatting tags and line breaks from description
func cleanDescription(s string) string {
	s = fmtc.Clean(s)
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\n", " ")

	return s
}

// escapeSpecDescription escapes description for _arguments specification
func escapeSpecDescription(s string) string {
	s = cleanDescription(s)
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `[`, `\[`)
	s = strings.ReplaceAll(s, `]`, `\]`)

	return s
}

// escapeSpecArg escapes argument specification text for _arguments
func escapeSpecArg(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	return strings.ReplaceAll(s, ":", `\:`)
}

// escapeDescribeDescription escapes completion description for _describe entries
func escapeDescribeDescription(s string) string {
	s = cleanDescription(s)
	s = strings.ReplaceAll(s, `\`, `\\`)

	return s
}

// escapeDescribeName escapes completion name for _describe entries
func escapeDescribeName(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, ":", `\:`)

	return s
}
