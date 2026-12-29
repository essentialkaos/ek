// Package completion provides methods for generating and installing shell
// completion scripts
package completion

// ////////////////////////////////////////////////////////////////////////////////// //
//                                                                                    //
//                         Copyright (c) 2026 ESSENTIAL KAOS                          //
//      Apache License, Version 2.0 <https://www.apache.org/licenses/LICENSE-2.0>     //
//                                                                                    //
// ////////////////////////////////////////////////////////////////////////////////// //

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/essentialkaos/ek/v14/errors"
	"github.com/essentialkaos/ek/v14/fsutil"
	"github.com/essentialkaos/ek/v14/options"
	"github.com/essentialkaos/ek/v14/usage"
	"github.com/essentialkaos/ek/v14/usage/completion/bash"
	"github.com/essentialkaos/ek/v14/usage/completion/fish"
	"github.com/essentialkaos/ek/v14/usage/completion/zsh"
)

// ////////////////////////////////////////////////////////////////////////////////// //

// Supported shell names
const (
	BASH = "bash"
	ZSH  = "zsh"
	FISH = "fish"
)

// ////////////////////////////////////////////////////////////////////////////////// //

var (
	// ErrRootRequired is returned when completion installation is attempted without
	// root privileges
	ErrRootRequired = errors.New("you must have superuser (root) privileges to install shell completions")

	// ErrInvalidName is returned when completion file name is invalid
	ErrInvalidName = errors.New("completion name is invalid")

	// ErrNothingInstalled is returned when no completion files were installed
	ErrNothingInstalled = errors.New("no completion files were installed")

	// ErrNilInfo is returned when usage info is nil
	ErrNilInfo = errors.New("usage info is nil")
)

// ////////////////////////////////////////////////////////////////////////////////// //

// getEUID is a wrapper around os.Geteuid for testability
var getEUID = os.Geteuid

// completionPaths defines candidate completion directories for each shell
var completionPaths = map[string][]string{
	BASH: {
		"/usr/share/bash-completion/completions",
		"/usr/local/share/bash-completion/completions",
		"/opt/homebrew/share/bash-completion/completions",
		"/etc/bash_completion.d",
		"/usr/local/etc/bash_completion.d",
		"/opt/homebrew/etc/bash_completion.d",
	},
	ZSH: {
		"/usr/share/zsh/site-functions",
		"/usr/local/share/zsh/site-functions",
		"/opt/homebrew/share/zsh/site-functions",
	},
	FISH: {
		"/usr/share/fish/vendor_completions.d",
		"/usr/local/share/fish/vendor_completions.d",
		"/opt/homebrew/share/fish/vendor_completions.d",
	},
}

// ////////////////////////////////////////////////////////////////////////////////// //

// Generate generates and writes completion files to the first existing
// completion directory for each supported shell (bash, zsh, fish).
//
// Generate requires root privileges and is intended for Unix systems; on
// unsupported platforms it returns ErrRootRequired.
//
// Optional fileExt arguments define file extensions accepted as positional
// arguments and option values.
//
// Returns ErrRootRequired if not running as root, ErrInvalidName if name is
// invalid, ErrNilInfo if info is nil, ErrNothingInstalled if no completion
// directories exist, or an aggregated error for failed writes.
func Generate(info *usage.Info, opts options.Map, name string, fileExt ...string) error {
	switch {
	case getEUID() != 0:
		return ErrRootRequired
	case !isValidName(name):
		return fmt.Errorf("%w: %q", ErrInvalidName, name)
	case info == nil:
		return ErrNilInfo
	}

	var errs errors.Errors
	var written int

	for _, shell := range []string{BASH, ZSH, FISH} {
		if getCompletionDir(shell) == "" {
			continue
		}

		var code string

		switch shell {
		case BASH:
			code = bash.GenerateWithOptions(info, opts, name, fileExt...)
		case ZSH:
			code = zsh.Generate(info, opts, name, fileExt...)
		case FISH:
			code = fish.GenerateWithOptions(info, opts, name, fileExt...)
		}

		err := writeCompletion(shell, name, code)

		if err != nil {
			errs = append(errs, err)
			continue
		}

		written++
	}

	if written == 0 && len(errs) == 0 {
		return ErrNothingInstalled
	}

	return errs.Join()
}

// isValidName returns true if name can be used as a plain completion file name
func isValidName(name string) bool {
	return name != "" && name != "." && name != ".." &&
		!strings.ContainsAny(name, `/\`) && !hasControlChars(name)
}

// hasControlChars returns true if value contains control characters
func hasControlChars(value string) bool {
	for _, r := range value {
		if r < 0x20 || r == 0x7F {
			return true
		}
	}

	return false
}

// writeCompletion writes completion code to the first available shell directory
func writeCompletion(shell, name, code string) error {
	dir := getCompletionDir(shell)

	if dir == "" {
		return fmt.Errorf("can't find %s completion directory", shell)
	}

	fileName := name

	switch shell {
	case ZSH:
		fileName = "_" + fileName
	case FISH:
		fileName = fileName + ".fish"
	}

	path := filepath.Join(dir, fileName)
	err := fsutil.WriteAtomic(path, []byte(code), 0644)

	if err != nil {
		return fmt.Errorf("can't write %s completion file: %w", shell, err)
	}

	if err := os.Chmod(path, 0644); err != nil {
		return fmt.Errorf("can't set %s completion file permissions: %w", shell, err)
	}

	return nil
}

// getCompletionDir returns first existing completion directory for shell
func getCompletionDir(shell string) string {
	for _, dir := range completionPaths[shell] {
		info, err := os.Stat(dir)

		if err == nil && info.IsDir() {
			return dir
		}
	}

	return ""
}
