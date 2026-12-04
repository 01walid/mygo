//go:build linux && !android && (amd64 || arm64) && !android

package ui

import "github.com/egoist/mygo/internal/platform"

// newGPURenderer returns no renderer: GTK 4 shows the frames native UI
// draws in memory, until the Vulkan renderer draws them into the DMA-BUFs
// the surface presents (platform.SurfaceNative.DMABUF).
func newGPURenderer(platform.SurfaceNative) (gpuRenderer, error) { return nil, nil }
