//go:build windows

package win32

// floatThunk calls the function of a floatFrame, whose address it takes in R0.
// It passes the integer and floating-point register arguments of the frame, and
// stores the results of the function in the frame. syscall calls it with the
// native calling convention, so it has no Go declaration.
func floatThunk()

// floatThunkAddress returns the address of floatThunk.
func floatThunkAddress() uintptr
