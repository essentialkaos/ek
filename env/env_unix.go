//go:build !windows

// Package env provides methods for working with environment variables
package env

// ////////////////////////////////////////////////////////////////////////////////// //
//                                                                                    //
//                         Copyright (c) 2026 ESSENTIAL KAOS                          //
//      Apache License, Version 2.0 <https://www.apache.org/licenses/LICENSE-2.0>     //
//                                                                                    //
// ////////////////////////////////////////////////////////////////////////////////// //

import (
	"os"
	"path/filepath"
	"syscall"
)

// ////////////////////////////////////////////////////////////////////////////////// //

// Which finds full path to some app
func Which(name string) string {
	for _, path := range filepath.SplitList(os.Getenv("PATH")) {
		full := filepath.Join(path, name)

		if syscall.Access(full, syscall.F_OK) == nil {
			return full
		}
	}

	return ""
}
