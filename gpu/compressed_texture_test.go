package gpu_test

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"slices"
	"testing"
	"unsafe"

	"github.com/bluescreen10/gamekit/gpu"
)

// solidBC7Block returns a BC7 block whose 16 texels all have the given color. Each
// channel must be even. The block uses mode 6: seven mode bits, then two equal 7-bit
// endpoints for each channel. All the other bits are 0.
func solidBC7Block(color [4]byte) []byte {
	const mode, modeBits, endpointBits = 1 << 6, 7, 7

	var low, high uint64 = mode, 0
	bit := modeBits
	for _, channel := range color {
		for range 2 {
			endpoint := uint64(channel >> 1)
			low |= endpoint << bit
			if bit >= 64 {
				high |= endpoint << (bit - 64)
			} else {
				high |= endpoint >> (64 - bit)
			}
			bit += endpointBits
		}
	}

	return binary.LittleEndian.AppendUint64(binary.LittleEndian.AppendUint64(nil, low), high)
}

func requireFormat(t *testing.T, b gpu.Backend, format gpu.Format) {
	t.Helper()
	if !slices.Contains(b.SupportedFormats(), format) {
		t.Skip("format not supported by this device")
	}
}

func TestCompressedTextureIsSampled(t *testing.T) {
	b := testBackend(t)
	requireFormat(t, b, gpu.FormatBC7Unorm)

	colors := [][4]byte{{200, 0, 0, 254}, {0, 200, 0, 254}, {0, 0, 200, 254}, {100, 100, 100, 254}}
	var blocks []byte
	for _, color := range colors {
		blocks = append(blocks, solidBC7Block(color)...)
	}
	upload := allocation(t, b, uint64(len(blocks)), gpu.MemoryHost)
	upload.Write(blocks, 0)
	tex := texture(t, b, gpu.TextureDescriptor{
		Width: 8, Height: 8, Format: gpu.FormatBC7Unorm,
		Usage: gpu.TextureSampled | gpu.TextureTransfer,
	})

	cmd := b.Begin()
	cmd.CopyBufferToTexture(tex, 0, 0, upload, 0)
	cmd.Barrier(gpu.StageTransfer, gpu.StageFragment, 0)
	b.Wait(b.Submit(cmd))

	nearest := sampler(t, b, gpu.SamplerDescriptor{})
	for i, color := range colors {
		u, v := float32(i%2)/2, float32(i/2)/2
		wantPixels(t, samplePixels(t, b, tex, nearest, [4]float32{u, v, u + 0.5, v + 0.5}), color, 1)
	}
}

func TestCompressedTextureCopies(t *testing.T) {
	b := testBackend(t)
	for _, tc := range []struct {
		name       string
		format     gpu.Format
		blockBytes int
	}{
		{"BC1", gpu.FormatBC1Unorm, 8},
		{"BC3", gpu.FormatBC3Unorm, 16},
		{"BC4", gpu.FormatBC4Unorm, 8},
		{"BC5", gpu.FormatBC5Unorm, 16},
		{"BC6H", gpu.FormatBC6HUFloat, 16},
		{"BC7", gpu.FormatBC7Unorm, 16},
		{"BC7-sRGB", gpu.FormatBC7Srgb, 16},
	} {
		// A 12x8 texture has mips of 3x2, 2x1, 1x1 and 1x1 blocks.
		for mip, blockCount := range []int{6, 2, 1, 1} {
			t.Run(fmt.Sprintf("%s/mip%d", tc.name, mip), func(t *testing.T) {
				requireFormat(t, b, tc.format)

				size := blockCount * tc.blockBytes
				upload := allocation(t, b, uint64(size+16), gpu.MemoryHost)
				readback := allocation(t, b, uint64(size+16), gpu.MemoryHost)
				want := make([]byte, size)
				for i := range want {
					want[i] = byte(i%61 + 1)
				}
				upload.Write(want, 16)
				readback.Write(bytes.Repeat([]byte{0xa5}, size+16), 0)
				tex := texture(t, b, gpu.TextureDescriptor{
					Width: 12, Height: 8, Mips: 4, Format: tc.format,
					Usage: gpu.TextureSampled | gpu.TextureTransfer,
				})

				cmd := b.Begin()
				cmd.CopyBufferToTexture(tex, uint32(mip), 0, upload, 16)
				cmd.Barrier(gpu.StageTransfer, gpu.StageTransfer, 0)
				cmd.CopyTextureToBuffer(readback, tex, uint32(mip), 0)
				b.Wait(b.Submit(cmd))

				got := unsafe.Slice((*byte)(readback.Ptr()), readback.Size())
				want = append(want, bytes.Repeat([]byte{0xa5}, 16)...)
				if !bytes.Equal(got, want) {
					t.Fatalf("texture copy = %v, want %v (including unchanged guard)", got, want)
				}
			})
		}
	}
}
