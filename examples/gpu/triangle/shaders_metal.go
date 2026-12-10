//go:build darwin && !gamekit_vulkan

package main

import _ "embed"

// Metal is the default GPU backend on macOS, as gpu/default selects it, so
// the program carries the shaders compiled for Metal.
var (
	//go:embed shaders/triangle.vert.metalbin
	vertexShader []byte

	//go:embed shaders/triangle.frag.metalbin
	fragmentShader []byte
)
