//go:build !linux && !darwin && !freebsd

package fsutil

// ////////////////////////////////////////////////////////////////////////////////// //
//                                                                                    //
//                         Copyright (c) 2026 ESSENTIAL KAOS                          //
//      Apache License, Version 2.0 <https://www.apache.org/licenses/LICENSE-2.0>     //
//                                                                                    //
// ////////////////////////////////////////////////////////////////////////////////// //

// ❗ Push changes current working directory and adds previous working directory to stack
func Push(dir string) string {
	panic("UNSUPPORTED")
	return ""
}

// ❗ Pop changes current working directory to previous in stack
func Pop() string {
	panic("UNSUPPORTED")
	return ""
}
