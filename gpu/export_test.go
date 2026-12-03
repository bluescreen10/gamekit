package gpu

// IsolateRegistry replaces the backend registry with an empty one until the
// returned function restores it. Tests use it to observe registry behavior
// without the backends that their test binary imports.
func IsolateRegistry() (restore func()) {
	return backends.Reset()
}
