package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"unicode"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// dragFile is a file dropped on the drag-and-drop demo, as the app read it.
type dragFile struct {
	name, size, line string
}

// dragRead reads the files of a drop: in a browser, from the paths the
// backend keeps them at, as from a disk.
func dragRead(paths []string) []dragFile {
	files := make([]dragFile, 0, len(paths))
	for _, p := range paths {
		f := dragFile{name: filepath.Base(p)}
		b, err := os.ReadFile(p)
		switch {
		case err != nil:
			f.size = err.Error()
		default:
			f.size = dragSize(len(b))
			// The first line of a text: printable, as binary files are not.
			line, _, _ := bytes.Cut(b, []byte("\n"))
			line = bytes.TrimSpace(line)
			if utf8.Valid(line) && !bytes.ContainsFunc(line, func(r rune) bool { return !unicode.IsPrint(r) && r != '\t' }) {
				f.line = string(line)
			}
		}
		files = append(files, f)
	}
	return files
}

func dragSize(n int) string {
	switch {
	case n < 1000:
		return fmt.Sprintf("%d bytes", n)
	case n < 1000*1000:
		return fmt.Sprintf("%.1f KB", float64(n)/1000)
	}
	return fmt.Sprintf("%.1f MB", float64(n)/1000/1000)
}

var (
	dropZone = ui.Style{Width: 440, Height: 150, Padding: s.Pad(12, 16), Gap: 8, Radius: 10, Justify: s.Center,
		Background: s.Palette.Surface, BorderWidth: 1, BorderColor: s.Palette.Border}
	dropOver  = dropZone.With(ui.Style{BorderWidth: 2, BorderColor: s.Palette.Accent})
	dropEmpty = ui.Style{AlignSelf: s.Stretch, Align: s.Center, Gap: 6, TextColor: s.Palette.TextMuted}
	dropName  = ui.Style{NoWrap: true, MaxWidth: 160}
	dropLine  = ui.Style{NoWrap: true, FontSize: 12, TextColor: s.Palette.TextMuted, Grow: 1}
)

func init() {
	demo("drag-and-drop", func(c *ui.Context) {
		files := ui.NewSignalFunc[[]dragFile](nil, nil)
		over := ui.NewSignal(false)
		ui.Column(c).Style(func() ui.Style {
			if over.Get() {
				return dropOver
			}
			return dropZone
		}).Label("Drop zone").OnFileDragOver(over.Set).OnFileDrop(func(paths []string) { files.Set(dragRead(paths)) }).Children(func() {
			ui.Dynamic(c, func() {
				fs := files.Get()
				if len(fs) == 0 {
					ui.Column(c).Style(dropEmpty).Children(func() {
						ui.Icon(c, iconFile)
						ui.Text(c, "Drop files here")
					})
					return
				}
				for i, f := range fs {
					if i == 3 {
						ui.Text(c, fmt.Sprintf("and %d more", len(fs)-i)).Style(small)
						break
					}
					ui.Row(c).Style(row).Children(func() {
						ui.Icon(c, iconFile)
						ui.Text(c, f.name).Style(dropName)
						ui.Text(c, f.size).Style(small.With(noWrap))
						if f.line != "" {
							ui.Text(c, "“"+f.line+"”").Style(dropLine)
						}
					})
				}
			})
		})
		status(c, "Read with os.ReadFile from the paths of the drop")
	})
}
