//go:build linux && !android && (amd64 || arm64)

package vulkan

// output is where a window's renderer shows its frames: DMA-BUFs the
// toolkit composites, or pixels in memory (dmabuf.go).
type output interface {
	// wide reports whether it takes frames of RGBA16Float.
	wide() bool
	// trim frees what it holds but what shows.
	trim()
	release()
	// name says what it is, for FrameInfo.
	name() string
}
