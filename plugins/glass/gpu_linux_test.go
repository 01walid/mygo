//go:build (amd64 || arm64) && !android

package glass

import (
	"errors"
	"testing"

	"github.com/egoist/mygo/internal/gpu"
	"github.com/egoist/mygo/internal/gpu/gputest"
	"github.com/egoist/mygo/internal/gpu/vulkan"
	"github.com/egoist/mygo/internal/scene"
)

// TestVulkan checks that Vulkan draws the glass and the blur as the CPU
// does, from the SPIR-V compiled ahead of time.
func TestVulkan(t *testing.T) {
	o, err := vulkan.NewOffscreen()
	if errors.Is(err, vulkan.ErrNoGPU) {
		t.Skip(err)
	}
	if err != nil {
		t.Fatal(err)
	}
	defer o.Release()
	t.Log(o.Info())
	for _, sc := range []struct {
		name  string
		scene func() *scene.Scene
	}{{"glass-vulkan", testScene}, {"blur-vulkan", blurScene}} {
		s := sc.scene()
		// Twice: the second frame draws with the pipelines the first made.
		for range 2 {
			pix, err := o.Render(s)
			if err != nil {
				t.Fatal(err)
			}
			gputest.Compare(t, sc.name, pix, s.Width*4, s)
		}
	}
}

// TestSPIRV checks that the SPIR-V compiled ahead of time comes from
// glass.glsl and blur.glsl and the renderer's head and tail as they are.
func TestSPIRV(t *testing.T) {
	if gpu.SourceSum(vulkan.EffectSource(glslSource)) != spirvSum {
		t.Error("glass.glsl or the Vulkan renderer's effect.glsl changed since shaders_linux.go was generated: run go generate ./plugins/glass on Linux")
	}
	if gpu.SourceSum(vulkan.EffectSource(blurGLSLSource)) != blurSPIRVSum {
		t.Error("blur.glsl or the Vulkan renderer's effect.glsl changed since shaders_linux.go was generated: run go generate ./plugins/glass on Linux")
	}
}
