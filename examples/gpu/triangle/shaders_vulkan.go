//go:build !darwin || gamekit_vulkan

package main

import _ "embed"

// Vulkan is the default GPU backend on Linux and Windows, and on macOS with
// the gamekit_vulkan build tag, as gpu/default selects it, so the program
// carries the shaders compiled to SPIR-V.
var (
	//go:embed shaders/triangle.vert.spv
	vertexShader []byte

	//go:embed shaders/triangle.frag.spv
	fragmentShader []byte
)
