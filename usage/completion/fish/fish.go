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
	"sort"
	"strings"

	"github.com/essentialkaos/ek/v14/fmtc"
	"github.com/essentialkaos/ek/v14/options"
	"github.com/essentialkaos/ek/v14/sortutil"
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

  set -l commands{{COMMAND_NAMES}}
  set -l arg_opts{{OPTION_ARG_TOKENS}}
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

  set -l commands{{COMMAND_NAMES}}
  set -l arg_opts{{OPTION_ARG_TOKENS}}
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
{{HELPER_FUNCS}}
{{GLOBAL_OPTS}}
{{COMMANDS}}`

// ////////////////////////////////////////////////////////////////////////////////// //

// ////////////////////////////////////////////////////////////////////////////////// //

// Generate generates fish completion code. Optional fileExt arguments define
// file extensions accepted as positional arguments and option values. If
// multiple extensions are given, files matching any of them are offered.
func Generate(info *usage.Info, name string, fileExt ...string) string {
	return GenerateWithOptions(info, nil, name, fileExt...)
}

// GenerateWithOptions generates fish completion code using options map metadata
func GenerateWithOptions(info *usage.Info, opts options.Map, name string, fileExt ...string) string {
	conflicts := getConflictMap(opts)
	argTokens := genOptionArgTokens(info, opts)
	safeName := sanitizeIdentifier(name)

	return strings.NewReplacer(
		"{{COMMAND_NAMES}}", genCommandNames(info),
		"{{OPTION_ARG_TOKENS}}", argTokens,
		"{{HELPER_FUNCS}}", genHelperFuncs(info, opts, argTokens, fileExt, needsFilesHelper(info, opts, fileExt), safeName),
		"{{GLOBAL_OPTS}}", genGlobalOptionCompletion(info, opts, conflicts, name, fileExt, safeName),
		"{{COMMANDS}}", genCommandsCompletion(info, opts, conflicts, name, fileExt, safeName),
		"{{COMPNAME}}", sanitizeComment(name),
		"{{COMPNAME_SAFE}}", safeName,
	).Replace(_FISH_TEMPLATE)
}

// ////////////////////////////////////////////////////////////////////////////////// //

// genOptionArgTokens returns quoted option tokens requiring argument
func genOptionArgTokens(info *usage.Info, opts options.Map) string {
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
		optV := getOptionMapValue(opt, opts)

		if !isRequiredOptionArg(opt, optV) {
			continue
		}

		for _, token := range optionRefTokens(getOptionNames(opt, optV)) {
			add(token)
		}
	}

	if len(tokens) == 0 {
		return ""
	}

	return " " + strings.Join(tokens, " ")
}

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

// getOptionMapValue returns option config from options map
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

// isRequiredOptionArg returns true if option requires argument
func isRequiredOptionArg(opt *usage.Option, optV *options.V) bool {
	if isBoolOption(opt, optV) {
		return false
	}

	if optV != nil && optV.Type == options.MIXED {
		return false
	}

	return !strings.HasPrefix(opt.Arg, "?")
}

// getOptionNames returns all short/long names for option including aliases
func getOptionNames(opt *usage.Option, optV *options.V) []optionRef {
	refs := []optionRef{{long: opt.Long, short: opt.Short}}

	if optV != nil {
		for _, aliasName := range parseOptionList(optV.Alias) {
			long, short := options.ParseOptionName(aliasName)

			if long != "" {
				refs = append(refs, optionRef{long: long, short: short})
			}
		}
	}

	return dedupeOptionRefs(refs)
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
			left, right := result[long][i], result[long][j]

			if left.long == right.long {
				return left.short < right.short
			}

			return sortutil.NaturalLess(left.long, right.long)
		})
	}

	return result
}

// genOptionUsedFunc generates helper to check used options
func genOptionUsedFunc(opts options.Map, argTokens string, safeName string) string {
	if len(opts) == 0 {
		return ""
	}

	optionUsedFuncTemplate := `function __fish_{{COMPNAME_SAFE}}_option_used
  set -l arg_opts{{ARG_OPTIONS}}
  set -l skip_next
  set -l end_opts

  for token in (commandline -opc)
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
        set -l name (string replace -r -- '=.*$' '' "$token")

        if contains -- "$name" $argv
          return 0
        end

        if not string match -q -- '*=*' "$token"
          if contains -- "$token" $arg_opts
            set skip_next "true"
          end
        end
      end
    end
  end

  return 1
end`

	return strings.NewReplacer(
		"{{ARG_OPTIONS}}", argTokens,
		"{{COMPNAME_SAFE}}", safeName,
	).Replace(optionUsedFuncTemplate)
}

// genHelperFuncs generates helper functions for generated completion
func genHelperFuncs(info *usage.Info, opts options.Map, argTokens string, fileExt []string, needFiles bool, safeName string) string {
	var funcs []string

	if fn := genOptionUsedFunc(opts, argTokens, safeName); fn != "" {
		funcs = append(funcs, fn)
	}

	if needFiles {
		funcs = append(funcs, genFilesFunc(fileExt, genFileOptionTokens(info, opts), safeName))
	}

	if len(funcs) == 0 {
		return ""
	}

	return "\n" + strings.Join(funcs, "\n\n") + "\n"
}

// genFileOptionTokens returns quoted option tokens that accept values
func genFileOptionTokens(info *usage.Info, opts options.Map) string {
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
		optV := getOptionMapValue(opt, opts)

		if isBoolOption(opt, optV) {
			continue
		}

		for _, token := range optionRefTokens(getOptionNames(opt, optV)) {
			add(token)
		}
	}

	if len(tokens) == 0 {
		return ""
	}

	return " " + strings.Join(tokens, " ")
}

// getBoundOptions returns resolved and deduplicated options bound to command
func getBoundOptions(cmd *usage.Command, info *usage.Info) []*usage.Option {
	var result []*usage.Option

	seen := make(map[string]bool)

	for _, optName := range cmd.BoundOptions {
		opt := info.GetOption(optName)

		if opt == nil || seen[opt.Long] {
			continue
		}

		seen[opt.Long] = true
		result = append(result, opt)
	}

	return result
}

// genCommandNames returns quoted names of supported commands
func genCommandNames(info *usage.Info) string {
	var names []string

	for _, cmd := range info.Commands {
		names = append(names, quoteFishString(cmd.Name))
	}

	if len(names) == 0 {
		return ""
	}

	return " " + strings.Join(names, " ")
}

// genFilePatterns returns quoted regex file patterns for given extensions
func genFilePatterns(fileExt []string) []string {
	var patterns []string

	seen := make(map[string]bool)

	for _, ext := range fileExt {
		if ext == "" || seen[ext] {
			continue
		}

		seen[ext] = true
		patterns = append(patterns, quoteFishString(extToRegex(ext)))
	}

	return patterns
}

// parseGlobClass parses glob character class starting at ext[start] == '['
// and returns regex-ready class content, negation flag, and index after ']'
func parseGlobClass(ext string, start int) (string, bool, int, bool) {
	i := start + 1
	negated := false

	if i < len(ext) && (ext[i] == '!' || ext[i] == '^') {
		negated = true
		i++
	}

	var class strings.Builder

	if i < len(ext) && ext[i] == ']' {
		class.WriteString(`\]`)
		i++
	}

	for i < len(ext) && ext[i] != ']' {
		c := ext[i]

		if c == '\\' && i+1 < len(ext) {
			i++
			c = ext[i]
		}

		if c == ']' || c == '\\' || c == '^' || c == '[' {
			class.WriteByte('\\')
		}

		class.WriteByte(c)
		i++
	}

	if i >= len(ext) || class.Len() == 0 {
		return "", false, start, false
	}

	return class.String(), negated, i, true
}

// extToRegex converts extension glob pattern to regex
func extToRegex(ext string) string {
	var buf strings.Builder

	buf.WriteString(`.*\.`)

	for i := 0; i < len(ext); i++ {
		c := ext[i]

		switch c {
		case '*':
			buf.WriteString(`.*`)
		case '?':
			buf.WriteByte('.')
		case '[':
			class, negated, end, ok := parseGlobClass(ext, i)

			if !ok {
				buf.WriteString(`\[`)
				continue
			}

			buf.WriteByte('[')

			if negated {
				buf.WriteByte('^')
			}

			buf.WriteString(class)
			buf.WriteByte(']')

			i = end
		case '.', '+', '(', ')', '|', '^', '$', '{', '}', '\\', ']':
			buf.WriteByte('\\')
			buf.WriteByte(c)
		default:
			buf.WriteByte(c)
		}
	}

	buf.WriteByte('$')

	return buf.String()
}

// genFilesFunc generates helper function for file completion
func genFilesFunc(fileExt []string, optionTokens string, safeName string) string {
	patterns := genFilePatterns(fileExt)

	patternList := ""

	if len(patterns) != 0 {
		patternList = " " + strings.Join(patterns, " ")
	}

	filesFuncTemplate := `function __fish_{{COMPNAME_SAFE}}_files
  set -l desc $argv[1]
  set -l option_tokens{{OPTION_TOKENS}}
  set -l comp (commandline -ct)
  set -l end_opts

  for token in (commandline -opc)
    if test "$token" = "--"
      set end_opts "true"
    end
  end

  if test -z "$end_opts"
    if string match -q -- '-*=*' "$comp"
      set -l opt_name (string replace -r -- '=.*$' '' "$comp")

      if contains -- "$opt_name" $option_tokens
        set comp (string replace -r -- '^[^=]*=' '' "$comp")
      end
    end
  end

  set -l unescaped (string unescape -- "$comp" 2>/dev/null)

  if test $status -eq 0
    set comp "$unescaped"
  end

  set -l escaped (string escape --style=script -- "$comp")
  set -l files (complete -C "'' $escaped")
  set -l patterns{{PATTERNS}}

  for file in $files
    set -l match

    if test (count $patterns) -eq 0
      set match 1
    else if string match -q -- '*/' "$file"
      set match 1
    else
      for pattern in $patterns
        if string match -q -r -i -- "$pattern" "$file"
          set match 1
          break
        end
      end
    end

    if test -n "$match"
      if test -n "$desc"
        printf '%s\t%s\n' "$file" "$desc"
      else
        printf '%s\n' "$file"
      end
    end
  end
end`

	return strings.NewReplacer(
		"{{PATTERNS}}", patternList,
		"{{OPTION_TOKENS}}", optionTokens,
		"{{COMPNAME_SAFE}}", safeName,
	).Replace(filesFuncTemplate)
}

// needsFilesHelper returns true if generated completion needs file helper
func needsFilesHelper(info *usage.Info, opts options.Map, fileExt []string) bool {
	if len(info.Args) != 0 {
		return true
	}

	for _, cmd := range info.Commands {
		if len(cmd.Args) != 0 {
			return true
		}
	}

	for _, opt := range info.Options {
		if !isBoolOption(opt, getOptionMapValue(opt, opts)) {
			return true
		}
	}

	return false
}

// genFileAction generates file completion action for helper function
func genFileAction(fileExt []string, desc string, safeName string) string {
	action := "(__fish_" + safeName + "_files"

	if desc != "" {
		action += " " + escapeFishWord(desc)
	}

	return action + ")"
}

// genFilesSpec generates completion specifications for file arguments
func genFilesSpec(args []string, cmd *usage.Command, name string, fileExt []string, safeName string) string {
	if len(args) == 0 {
		return ""
	}

	var buf strings.Builder

	for index, arg := range args {
		arg = strings.TrimPrefix(arg, "?")

		isRest := strings.HasSuffix(arg, "…") || strings.HasSuffix(arg, "...")
		desc := cleanArgPlaceholder(arg)
		condition := "__fish_" + safeName + "_no_command"

		if cmd != nil {
			condition = "__fish_" + safeName + "_using_command " + escapeFishWord(cmd.Name)
		}

		if isRest {
			condition += fmt.Sprintf("; and test (__fish_%s_get_arg_count) -ge %d", safeName, index)
		} else {
			condition += fmt.Sprintf("; and test (__fish_%s_get_arg_count) -eq %d", safeName, index)
		}

		fmt.Fprintf(&buf, "complete -c %s -n %s -f -a %s\n",
			quoteFishArg(name),
			quoteFishString(condition),
			quoteFishString(genFileAction(fileExt, desc, safeName)),
		)

		if isRest {
			break
		}
	}

	return buf.String()
}

// cleanArgPlaceholder returns placeholder text for description
func cleanArgPlaceholder(arg string) string {
	arg = strings.TrimPrefix(arg, "?")

	if strings.HasSuffix(arg, "…") {
		arg = strings.TrimSuffix(arg, "…")
	} else if strings.HasSuffix(arg, "...") {
		arg = strings.TrimSuffix(arg, "...")
	}

	return cleanDescription(arg)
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
	case strings.ContainsRune("_-./:+@,", r):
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
func genGlobalOptionCompletion(info *usage.Info, opts options.Map, conflicts map[string][]optionRef, name string, fileExt []string, safeName string) string {
	var buf bytes.Buffer

	fmt.Fprintf(&buf, "complete -f -c %s\n", quoteFishArg(name))

	nonGlobalOptions := make(map[string]bool)

	for _, cmd := range info.Commands {
		for _, opt := range getBoundOptions(cmd, info) {
			nonGlobalOptions[opt.Long] = true
		}
	}

	for _, opt := range info.Options {
		if nonGlobalOptions[opt.Long] {
			continue
		}

		buf.WriteString(genOptionCompletion(opt, opts, conflicts, name, "", fileExt, safeName))
	}

	if len(info.Commands) == 0 {
		buf.WriteString(genFilesSpec(info.Args, nil, name, fileExt, safeName))
	}

	return buf.String()
}

// genCommandsCompletion generates completion for all commands
func genCommandsCompletion(info *usage.Info, opts options.Map, conflicts map[string][]optionRef, name string, fileExt []string, safeName string) string {
	if len(info.Commands) == 0 {
		return ""
	}

	var blocks []string

	for _, cmd := range info.Commands {
		var block strings.Builder

		block.WriteString(genCommandCompletion(cmd, name, safeName))

		args := cmd.Args

		if len(args) == 0 {
			args = info.Args
		}

		for _, opt := range getBoundOptions(cmd, info) {
			block.WriteString(genOptionCompletion(opt, opts, conflicts, name, cmd.Name, fileExt, safeName))
		}

		if len(args) != 0 {
			block.WriteString(genFilesSpec(args, cmd, name, fileExt, safeName))
		}

		blocks = append(blocks, strings.TrimSuffix(block.String(), "\n"))
	}

	return strings.Join(blocks, "\n\n") + "\n"
}

// genOptionCompletion generates completion for option
func genOptionCompletion(opt *usage.Option, opts options.Map, conflicts map[string][]optionRef, name, cmd string, fileExt []string, safeName string) string {
	var result bytes.Buffer

	optV := getOptionMapValue(opt, opts)
	isBool := isBoolOption(opt, optV)
	hasArg := !isBool
	condition := genOptionCondition(opt, optV, conflicts, cmd, hasArg, safeName)

	for _, ref := range getOptionNames(opt, optV) {
		if ref.long == "" {
			continue
		}

		var buf bytes.Buffer

		buf.WriteString("complete")

		if !hasArg {
			buf.WriteString(" -f")
		}

		fmt.Fprintf(&buf, " -n %s ", quoteFishString(condition))
		fmt.Fprintf(&buf, "-c %s ", quoteFishArg(name))
		fmt.Fprintf(&buf, "-l %s ", quoteFishArg(ref.long))

		if ref.short != "" {
			if len(ref.short) == 1 {
				fmt.Fprintf(&buf, "-s %s ", quoteFishArg(ref.short))
			} else {
				fmt.Fprintf(&buf, "-o %s ", quoteFishArg(ref.short))
			}
		}

		// Optional arguments may consume a following non-option word,
		// so fish needs -r to complete space-separated values
		if hasArg {
			fmt.Fprintf(&buf, "-r ")
		}

		if hasArg {
			desc := cleanArgPlaceholder(opt.Arg)
			fmt.Fprintf(&buf, "-f -a %s ", quoteFishString(genFileAction(fileExt, desc, safeName)))
		}

		fmt.Fprintf(&buf, "-d %s\n", quoteFishString(cleanDescription(opt.Desc)))

		result.WriteString(buf.String())
	}

	return result.String()
}

// genOptionCondition generates completion condition for option
func genOptionCondition(opt *usage.Option, optV *options.V, conflicts map[string][]optionRef, cmd string, hasArg bool, safeName string) string {
	condition := "__fish_" + safeName + "_no_command"

	if cmd != "" {
		condition = "__fish_" + safeName + "_using_command " + escapeFishWord(cmd)
	}

	var excluded []string

	seen := make(map[string]bool)

	add := func(tokens []string) {
		for _, token := range tokens {
			if seen[token] {
				continue
			}

			seen[token] = true
			excluded = append(excluded, escapeFishWord(token))
		}
	}

	if optV != nil && !optV.Mergeable {
		add(optionRefTokens(getOptionNames(opt, optV)))
	}

	if conflicts != nil {
		add(optionRefTokens(conflicts[opt.Long]))
	}

	if len(excluded) != 0 {
		check := "not __fish_" + safeName + "_option_used " + strings.Join(excluded, " ")

		if hasArg {
			condition += "; and begin; not string match -q -- '-*' (commandline -ct); or " + check + "; end"
		} else {
			condition += "; and " + check
		}
	}

	return condition
}

// genCommandCompletion generates completion for command
func genCommandCompletion(cmd *usage.Command, name string, safeName string) string {
	var buf bytes.Buffer

	fmt.Fprintf(&buf, "complete -f -n %s ", quoteFishString("__fish_"+safeName+"_no_command"))
	fmt.Fprintf(&buf, "-c %s ", quoteFishArg(name))
	fmt.Fprintf(&buf, "-a %s ", quoteFishString(escapeFishWord(cmd.Name)))
	fmt.Fprintf(&buf, "-d %s\n", quoteFishString(cleanDescription(cmd.Desc)))

	return buf.String()
}
