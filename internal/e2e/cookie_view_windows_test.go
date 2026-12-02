//go:build windows && (amd64 || arm64)

package e2e

import (
	"os"
	"os/exec"
	"slices"
	"strings"
	"syscall"
	"testing"
	"unsafe"

	"github.com/egoist/mygo/internal/wait"
)

func TestCookieViewReleased(t *testing.T) {
	// Not t.TempDir: the browser processes outlive the helper for a
	// moment and keep files of the folder open.
	folder, err := os.MkdirTemp("", "mygo-cookie-view-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		wait.Until(t, "WebView2's browser processes to let go of "+folder, func() bool { return os.RemoveAll(folder) == nil })
	})
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^$")
	cmd.Env = append(os.Environ(), "MYGO_E2E_COOKIE_VIEW=1", "WEBVIEW2_USER_DATA_FOLDER="+folder)
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "cookie view: released\n") {
		t.Errorf("exit: %v, output %q", err, out)
	}
}

func webViewProcesses() []int {
	snap, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil
	}
	defer syscall.CloseHandle(snap)
	children := map[int][]int{}
	names := map[int]string{}
	var e syscall.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	for err := syscall.Process32First(snap, &e); err == nil; err = syscall.Process32Next(snap, &e) {
		children[int(e.ParentProcessID)] = append(children[int(e.ParentProcessID)], int(e.ProcessID))
		names[int(e.ProcessID)] = syscall.UTF16ToString(e.ExeFile[:])
	}
	var out []int
	seen := map[int]bool{os.Getpid(): true}
	for queue := slices.Clone(children[os.Getpid()]); len(queue) > 0; queue = queue[1:] {
		p := queue[0]
		if seen[p] {
			continue
		}
		seen[p] = true
		if strings.EqualFold(names[p], "msedgewebview2.exe") {
			out = append(out, p)
		}
		queue = append(queue, children[p]...)
	}
	return out
}
