package support

// ////////////////////////////////////////////////////////////////////////////////// //
//                                                                                    //
//                         Copyright (c) 2026 ESSENTIAL KAOS                          //
//      Apache License, Version 2.0 <https://www.apache.org/licenses/LICENSE-2.0>     //
//                                                                                    //
// ////////////////////////////////////////////////////////////////////////////////// //

// ////////////////////////////////////////////////////////////////////////////////// //

// appendSystemInfo appends system info
//
// Collecting system info is not implemented for FreeBSD, so the System section
// is left empty
func (i *Info) appendSystemInfo() {}

// appendOSInfo appends OS info
//
// Collecting OS info is not implemented for FreeBSD, so the OS section is left
// empty
func (i *Info) appendOSInfo() {}
