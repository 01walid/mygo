//go:build linux && !android && (amd64 || arm64)

package linux

import (
	"unsafe"

	"github.com/egoist/mygo/internal/platform"
)

// Assistive technology, such as Orca, reads GTK 4 applications through
// the GtkAccessible interface, which GTK bridges to AT-SPI itself: no ATK.
// The content's elements are not given to it yet, which takes a
// GtkAccessible of MyGo's own for each, nor is the page of a web view
// under native UI: the surface is a widget of no role of its own.

// UpdateAccessibility would show assistive technology the content's last
// frame.
func (s *surface) UpdateAccessibility(tree *platform.AccessTree) {}

// destroyAccess lets go of what assistive technology had of the surface.
func (s *surface) destroyAccess() {}

// slot returns the address of a function pointer in a C structure.
func slot(p ptr, offset uintptr) *ptr {
	return (*ptr)(unsafe.Add(*(*unsafe.Pointer)(unsafe.Pointer(&p)), offset))
}
