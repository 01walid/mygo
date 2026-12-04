//go:build linux && !android && (amd64 || arm64) && !android

package e2e

import (
	"bytes"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/internal/linux"
	"github.com/egoist/mygo/transfer"
)

// x11Clipboard reads the clipboard as an X client apart from GTK does: its
// targets, and the bytes of target. GTK 4 reads only the targets that are
// MIME types, which KDE's hint of concealed content, read by Klipper, is
// not. ok is false off X11.
func x11Clipboard(target string) (targets []string, value []byte, ok bool) {
	return linux.TestX11Selection(target)
}

func TestUnifiedClipboardGTKForeignHTML(t *testing.T) {
	xclip, err := exec.LookPath("xclip")
	if err != nil {
		t.Skip("xclip is needed to exercise a non-MyGo selection owner")
	}
	preserveClipboard(t)
	const html = "<b>foreign HTML 日本語</b>"
	cmd := exec.Command(xclip, "-selection", "clipboard", "-target", "text/html")
	cmd.Stdin = strings.NewReader(html)
	// xclip forks a selection owner after publishing. Its child exits when
	// cleanup restores the clipboard and GTK takes ownership back.
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	eventually(t, "foreign HTML selection", func() bool { return slices.Contains(mygo.Clipboard.Formats(), transfer.HTML) })
	b, err := mygo.Clipboard.ReadFormat(transfer.HTML)
	if err != nil || !bytes.Equal(b, []byte(html)) {
		t.Fatalf("foreign HTML bytes %q: %v", b, err)
	}
	if got := mygo.Clipboard.ReadHTML(); got != html {
		t.Fatalf("native HTML convenience %q", got)
	}
}
