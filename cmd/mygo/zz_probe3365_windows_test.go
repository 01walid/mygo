//go:build windows

package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/egoist/mygo/internal/wait"
)

// TestProbe3365 runs a real helper.exe from the placed resources as the
// child of a running "app" (cmd.exe), changes it, and places builds.
func TestProbe3365(t *testing.T) {
	tmp := t.TempDir()
	hsrc := filepath.Join(tmp, "h")
	os.MkdirAll(hsrc, 0o755)
	os.WriteFile(filepath.Join(hsrc, "go.mod"), []byte("module h\n"), 0o644)
	os.WriteFile(filepath.Join(hsrc, "main.go"), []byte("package main\nimport \"time\"\nvar v = \"1\"\nfunc main() { time.Sleep(time.Hour); println(v) }\n"), 0o644)
	src, dir := filepath.Join(tmp, "src"), filepath.Join(tmp, "dir")
	os.MkdirAll(filepath.Join(src, "bin"), 0o755)
	os.MkdirAll(dir, 0o755)
	helper := filepath.Join(src, "bin", "helper.exe")
	build := func(v string) {
		cmd := exec.Command("go", "build", "-o", helper, "-ldflags", "-X main.v="+v+v+v)
		cmd.Dir = hsrc
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	res := []resource{{name: "bin", src: filepath.Join(src, "bin")}}
	n := 0
	stage := func() string {
		n++
		s := filepath.Join(tmp, "stage", string(rune('a'+n)))
		os.MkdirAll(s, 0o755)
		os.WriteFile(filepath.Join(s, "app.exe"), []byte{byte('0' + n)}, 0o644)
		return s
	}
	build("1")
	if err := placeDevBuild(stage(), dir, res, func() { t.Fatal("stopped") }); err != nil {
		t.Fatal(err)
	}
	placed := filepath.Join(dir, "bin", "helper.exe")
	app := exec.Command("cmd", "/c", placed)
	if err := app.Start(); err != nil {
		t.Fatal(err)
	}
	waited := make(chan struct{})
	go func() { app.Wait(); close(waited) }()
	wait.Until(t, "helper started", func() bool { return len(processTree(uint32(app.Process.Pid))) > 1 })
	t.Logf("tree: %v", processTree(uint32(app.Process.Pid)))

	build("2")
	err := placeBuild(stage(), dir, res)
	var inUse *resourceInUseError
	t.Logf("placeBuild while running: %v", err)
	if !errors.As(err, &inUse) {
		t.Fatalf("placeBuild over a running helper: %v, want resourceInUseError", err)
	}
	stops := 0
	err = placeDevBuild(stage(), dir, res, func() {
		stops++
		tree := processTree(uint32(app.Process.Pid))
		h, err := syscall.OpenProcess(syscall.SYNCHRONIZE, false, tree[len(tree)-1])
		if err != nil {
			t.Fatal(err)
		}
		defer syscall.CloseHandle(h)
		kill(app)
		ev, _ := syscall.WaitForSingleObject(h, 0)
		t.Logf("helper ended when kill returned: %v", ev == syscall.WAIT_OBJECT_0)
		<-waited
	})
	if err != nil || stops != 1 {
		t.Fatalf("placeDevBuild: %v, stops %d", err, stops)
	}
	a, _ := os.ReadFile(helper)
	b, _ := os.ReadFile(placed)
	if !bytes.Equal(a, b) {
		t.Fatal("placed helper is not the new one")
	}
	t.Log("placeDevBuild replaced the running helper after stopping the app")

	// Something else keeps it: the build fails by name.
	other := exec.Command(placed)
	if err := other.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { other.Process.Kill(); other.Wait() }()
	build("3")
	err = placeDevBuild(stage(), dir, res, func() {})
	t.Logf("held by another program: %v", err)
	if !errors.As(err, &inUse) {
		t.Fatalf("want resourceInUseError, got %v", err)
	}
}
