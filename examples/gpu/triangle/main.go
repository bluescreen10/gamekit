// Command triangle draws a triangle into a native window with the gpu
// package: the smallest complete program that renders and presents a frame.
package main

//go:generate go run ../../../gpu/testdata/generate.go -dir shaders

import (
	"runtime"
	"time"

	"github.com/bluescreen10/gamekit/gpu"
	_ "github.com/bluescreen10/gamekit/gpu/default"
	"github.com/bluescreen10/gamekit/ui"
	_ "github.com/bluescreen10/gamekit/ui/default"
	"github.com/bluescreen10/gamekit/utils"
)

// vertex matches Vertex in shaders/triangle.vert.glsl.
type vertex struct {
	position [2]float32
	color    [3]float32
}

func main() {
	runtime.LockOSThread()

	// A native window.
	app, err := ui.New(nil)
	if err != nil {
		panic(err)
	}
	window, err := app.CreateWindow(ui.WindowOptions{
		Title:     "Triangle",
		Size:      ui.Size{Width: 640, Height: 480},
		Resizable: true,
	})
	if err != nil {
		panic(err)
	}
	defer window.Close()

	// The GPU, and a swapchain that presents into the window.
	device, err := gpu.New(nil)
	if err != nil {
		panic(err)
	}
	if err := device.Init(); err != nil {
		panic(err)
	}
	defer device.Destroy()

	surface, err := device.CreateSurface(window)
	if err != nil {
		panic(err)
	}
	size := window.FramebufferSize()
	swapchain, err := device.CreateSwapchain(surface, gpu.SwapchainDescriptor{
		Width:  uint32(size.Width),
		Height: uint32(size.Height),
	})
	if err != nil {
		panic(err)
	}
	defer device.DestroySwapchain(swapchain)

	// A pipeline. It has no vertex layout: the vertex shader reads the
	// vertices from a buffer, through the buffer's address.
	pipeline := device.CreateGraphicsPipeline(gpu.PipelineDescriptor{
		VertexShader:   vertexShader,
		FragmentShader: fragmentShader,
		Topology:       gpu.TopologyTriangles,
		ColorFormats:   []gpu.Format{device.SwapchainFormat(swapchain)},
	})
	defer device.DestroyPipeline(pipeline)

	// The vertices, in clip space with y pointing down.
	triangle := []vertex{
		{position: [2]float32{0, -0.7}, color: [3]float32{1, 0, 0}},
		{position: [2]float32{0.7, 0.7}, color: [3]float32{0, 1, 0}},
		{position: [2]float32{-0.7, 0.7}, color: [3]float32{0, 0, 1}},
	}
	vertices := utils.ToBytesSlice(triangle)
	vertexBuffer := device.Alloc(uint64(len(vertices)), gpu.MemoryHost, "triangle")
	defer device.Free(vertexBuffer)
	vertexBuffer.Write(vertices, 0)
	vertexBufferAddress := vertexBuffer.Addr()

	for !window.ShouldClose() {
		window.PollEvents()

		// Follow the window's size, and pause while it is minimized.
		newSize := window.FramebufferSize()
		if !newSize.IsValid() {
			time.Sleep(time.Second / 60)
			continue
		}
		if newSize != size {
			size = newSize
			device.ResizeSwapchain(swapchain, uint32(size.Width), uint32(size.Height))
		}

		target, fence := device.AcquireNext(swapchain)
		device.Wait(fence)

		cmd := device.Begin()
		cmd.BeginRenderPass(gpu.RenderTargets{
			Color: []gpu.ColorAttachment{{
				Texture: target,
				Load:    gpu.LoadClear,
				Store:   gpu.StoreKeep,
				Clear:   [4]float32{0, 0, 0, 1},
			}},
		})
		cmd.SetPipeline(pipeline)

		// The draw's root data is the address of the vertex buffer.
		cmd.Draw(utils.ToBytes(&vertexBufferAddress), uint32(len(triangle)), 1, 0, 0)
		cmd.EndRenderPass()
		device.Present(swapchain, cmd)
	}
}
