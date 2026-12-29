//go:build !linux && !darwin

// Package signal provides methods for handling POSIX signals
package signal

// ////////////////////////////////////////////////////////////////////////////////// //
//                                                                                    //
//                         Copyright (c) 2026 ESSENTIAL KAOS                          //
//      Apache License, Version 2.0 <https://www.apache.org/licenses/LICENSE-2.0>     //
//                                                                                    //
// ////////////////////////////////////////////////////////////////////////////////// //

import (
	"os"
	"syscall"
)

// ////////////////////////////////////////////////////////////////////////////////// //

// Signal codes are placeholders with arbitrary values on unsupported platforms;
// do not compare, serialize, or rely on their numeric values
const (
	ABRT   = syscall.Signal(0)  // ❗ ABRT signal code
	ALRM   = syscall.Signal(1)  // ❗ ALRM signal code
	BUS    = syscall.Signal(2)  // ❗ BUS signal code
	CHLD   = syscall.Signal(3)  // ❗ CHLD signal code
	CONT   = syscall.Signal(4)  // ❗ CONT signal code
	FPE    = syscall.Signal(5)  // ❗ FPE signal code
	HUP    = syscall.Signal(6)  // ❗ HUP signal code
	ILL    = syscall.Signal(7)  // ❗ ILL signal code
	INT    = syscall.Signal(8)  // ❗ INT signal code
	IO     = syscall.Signal(9)  // ❗ IO signal code
	IOT    = syscall.Signal(10) // ❗ IOT signal code
	KILL   = syscall.Signal(11) // ❗ KILL signal code
	PIPE   = syscall.Signal(12) // ❗ PIPE signal code
	PROF   = syscall.Signal(13) // ❗ PROF signal code
	QUIT   = syscall.Signal(14) // ❗ QUIT signal code
	SEGV   = syscall.Signal(15) // ❗ SEGV signal code
	STOP   = syscall.Signal(16) // ❗ STOP signal code
	SYS    = syscall.Signal(17) // ❗ SYS signal code
	TERM   = syscall.Signal(18) // ❗ TERM signal code
	TRAP   = syscall.Signal(19) // ❗ TRAP signal code
	TSTP   = syscall.Signal(20) // ❗ TSTP signal code
	TTIN   = syscall.Signal(21) // ❗ TTIN signal code
	TTOU   = syscall.Signal(22) // ❗ TTOU signal code
	URG    = syscall.Signal(23) // ❗ URG signal code
	USR1   = syscall.Signal(24) // ❗ USR1 signal code
	USR2   = syscall.Signal(25) // ❗ USR2 signal code
	VTALRM = syscall.Signal(26) // ❗ VTALRM signal code
	WINCH  = syscall.Signal(27) // ❗ WINCH signal code
	XCPU   = syscall.Signal(28) // ❗ XCPU signal code
	XFSZ   = syscall.Signal(29) // ❗ XFSZ signal code
)

// ////////////////////////////////////////////////////////////////////////////////// //

// ❗ Send sends the given signal to the process with the specified pid
func Send(pid int, signal syscall.Signal) error {
	panic("UNSUPPORTED")
}

// ❗ GetByName returns the signal matching the given name or an error if it is unknown
func GetByName(name string) (syscall.Signal, error) {
	panic("UNSUPPORTED")
}

// ❗ GetByCode returns the signal matching the given numeric code or an error if it
// is unknown
func GetByCode(code int) (syscall.Signal, error) {
	panic("UNSUPPORTED")
}

// ////////////////////////////////////////////////////////////////////////////////// //

// ❗ Handlers maps signals to their associated handler functions
type Handlers map[os.Signal]func()

// ////////////////////////////////////////////////////////////////////////////////// //

// ❗ Track starts synchronous handling of registered signals using the [Handlers] map
func (h Handlers) Track() {
	panic("UNSUPPORTED")
}

// ❗ TrackAsync starts asynchronous handling of registered signals using the [Handlers]
// map
func (h Handlers) TrackAsync() {
	panic("UNSUPPORTED")
}
