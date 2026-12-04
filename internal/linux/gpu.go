//go:build linux && !android && (amd64 || arm64)

package linux

import (
	"log"
	"os"
	"path/filepath"
)

// GTK 4 draws windows with its GSK renderer: with Vulkan or OpenGL, which
// load the GPU's driver, where there is one. Without a GPU, Mesa draws
// Vulkan and OpenGL on the CPU (lavapipe and llvmpipe), loading LLVM and
// redrawing whole windows with it, where GSK's Cairo renderer draws in
// memory what changed: rendererEnv picks Cairo then, and turns GDK's GL
// and Vulkan off, which X11 would otherwise still set up (and load the
// drivers for). Native UI draws on the CPU there, and hands GTK the
// pixels; with a GPU, GTK keeps its own choice.

// rendererEnv returns the variables to set, before GTK starts, so that GTK
// draws without the GPU where there is none (gpu false) or MYGO_GPU=0
// asks, unless the user chose GTK's renderer with GSK_RENDERER, GDK_DISABLE
// or GDK_DEBUG. GDK_DISABLE came with GTK 4.16; GDK_DEBUG says the same
// before.
func rendererEnv(getenv func(string) string, gpu bool, minor uint32) map[string]string {
	if gpu && getenv("MYGO_GPU") != "0" {
		return nil
	}
	if getenv("GSK_RENDERER") != "" || getenv("GDK_DISABLE") != "" || getenv("GDK_DEBUG") != "" {
		return nil
	}
	env := map[string]string{"GSK_RENDERER": "cairo"}
	if minor >= 16 {
		env["GDK_DISABLE"] = "gl,vulkan"
	} else {
		env["GDK_DEBUG"] = "gl-disable,vulkan-disable"
	}
	return env
}

// chooseRenderer sets rendererEnv's variables, saying when there is no GPU.
func chooseRenderer() {
	gpu := gpuDevice()
	env := rendererEnv(os.Getenv, gpu, gtkMinor)
	if env != nil && !gpu {
		if _, err := os.Stat("/dev/dxg"); err == nil {
			log.Print("mygo: drawing without the GPU: Mesa draws on the CPU in WSL, unless GALLIUM_DRIVER=d3d12")
		}
	}
	for k, v := range env {
		os.Setenv(k, v)
	}
}

// gpuDevice reports whether the system has a device Vulkan or OpenGL could
// draw on: NVIDIA's, or a render node of a DRM driver with 3D. Mesa draws
// on the CPU, loading as much as a GPU's driver for nothing, on
// display-only drivers, as virtual machines and servers have, and on WSL's
// device unless GALLIUM_DRIVER=d3d12 gives it the GPU.
func gpuDevice() bool { return gpuDeviceIn("/", os.Getenv("GALLIUM_DRIVER")) }

// displayOnly are DRM drivers that only show what the CPU drew.
var displayOnly = map[string]bool{
	"simpledrm": true, "simple-framebuffer": true, "bochs": true, "bochs-drm": true, "cirrus": true,
	"cirrus-qemu": true, "vboxvideo": true, "hyperv_drm": true, "ast": true, "mgag200": true, "udl": true,
	"vkms": true,
}

func gpuDeviceIn(root, gallium string) bool {
	if m, _ := filepath.Glob(filepath.Join(root, "dev", "nvidia*")); len(m) > 0 {
		return true
	}
	nodes, _ := filepath.Glob(filepath.Join(root, "sys", "class", "drm", "renderD*"))
	for _, node := range nodes {
		driver, err := os.Readlink(filepath.Join(node, "device", "driver"))
		if err != nil || !displayOnly[filepath.Base(driver)] {
			return true // a GPU's, or one to probe
		}
	}
	if _, err := os.Stat(filepath.Join(root, "dev", "dxg")); err == nil {
		return gallium == "d3d12"
	}
	return false
}
