package pid

// ////////////////////////////////////////////////////////////////////////////////// //
//                                                                                    //
//                         Copyright (c) 2026 ESSENTIAL KAOS                          //
//      Apache License, Version 2.0 <https://www.apache.org/licenses/LICENSE-2.0>     //
//                                                                                    //
// ////////////////////////////////////////////////////////////////////////////////// //

import (
	"os/exec"
	"strconv"
)

// ////////////////////////////////////////////////////////////////////////////////// //

// IsWorks returns true if process with PID from PID file is working
func IsWorks(name string) bool {
	pid, err := Get(name)

	if err != nil {
		return false
	}

	return IsProcessWorks(pid)
}

// IsProcessWorks returns true if process with given PID is working
func IsProcessWorks(pid int) bool {
	return exec.Command("/usr/bin/procstat", strconv.Itoa(pid)).Run() == nil
}
