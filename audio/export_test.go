package audio

// OpenDevice returns a Mixer on a device that the test made, without the
// registry. Tests use it with a null.Device to control the output.
func OpenDevice(device Device, config *Config) (*Mixer, error) {
	if config == nil {
		config = &Config{}
	}
	return open(device, config)
}

// IsolateRegistry replaces the backend registry with an empty one until the
// returned function restores it.
func IsolateRegistry() (restore func()) {
	return backends.Reset()
}
