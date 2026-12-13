//go:build linux || darwin || freebsd

package fsutil

// ////////////////////////////////////////////////////////////////////////////////// //
//                                                                                    //
//                         Copyright (c) 2026 ESSENTIAL KAOS                          //
//      Apache License, Version 2.0 <https://www.apache.org/licenses/LICENSE-2.0>     //
//                                                                                    //
// ////////////////////////////////////////////////////////////////////////////////// //

import (
	"os"
	"sync"
)

// ////////////////////////////////////////////////////////////////////////////////// //

var (
	dirStack   []string   // current stack
	dirStackMu sync.Mutex // protection mutex
)

// ////////////////////////////////////////////////////////////////////////////////// //

// Push changes current working directory and adds previous working directory to stack
// best-effort; failure yields empty string
func Push(dir string) string {
	dirStackMu.Lock()
	defer dirStackMu.Unlock()

	var wd string

	if dirStack == nil {
		wd, _ = os.Getwd()
		dirStack = append(dirStack, wd)
	}

	err := os.Chdir(dir)

	if err != nil {
		return ""
	}

	wd, _ = os.Getwd()

	dirStack = append(dirStack, wd)

	return wd
}

// Pop changes current working directory to previous in stack
// best-effort; failure yields empty string
func Pop() string {
	dirStackMu.Lock()
	defer dirStackMu.Unlock()

	var wd string

	if dirStack == nil {
		wd, _ = os.Getwd()
		dirStack = append(dirStack, wd)
	}

	dl := len(dirStack)

	switch dl {

	case 0, 1:
		// nop

	default:
		err := os.Chdir(dirStack[dl-2])

		if err != nil {
			return ""
		}

		dirStack = dirStack[0 : dl-1]
	}

	wd, _ = os.Getwd()

	return wd
}
