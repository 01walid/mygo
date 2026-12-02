package shader

import (
	"testing"

	"github.com/egoist/mygo/internal/gpu"
	"github.com/egoist/mygo/internal/shader"
)

// The renderers bind the backdrop where the bridge reads it.
func TestBackdropImage(t *testing.T) {
	if gpu.BackdropImage != shader.BackdropImage {
		t.Fatalf("renderers bind the backdrop as image %d, shaders read image %d", gpu.BackdropImage, shader.BackdropImage)
	}
}
