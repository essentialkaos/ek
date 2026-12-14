package log

// ////////////////////////////////////////////////////////////////////////////////// //
//                                                                                    //
//                         Copyright (c) 2026 ESSENTIAL KAOS                          //
//      Apache License, Version 2.0 <https://www.apache.org/licenses/LICENSE-2.0>     //
//                                                                                    //
// ////////////////////////////////////////////////////////////////////////////////// //

// NilLogger is an ILogger-compatible logger that silently discards all messages
type NilLogger struct{}

// ////////////////////////////////////////////////////////////////////////////////// //

// Aux does nothing
func (l *NilLogger) Aux(f string, a ...any) error {
	return nil
}

// Debug does nothing
func (l *NilLogger) Debug(f string, a ...any) error {
	return nil
}

// Info does nothing
func (l *NilLogger) Info(f string, a ...any) error {
	return nil
}

// Warn does nothing
func (l *NilLogger) Warn(f string, a ...any) error {
	return nil
}

// Error does nothing
func (l *NilLogger) Error(f string, a ...any) error {
	return nil
}

// Crit does nothing
func (l *NilLogger) Crit(f string, a ...any) error {
	return nil
}

// Print does nothing
func (l *NilLogger) Print(level uint8, f string, a ...any) error {
	return nil
}
