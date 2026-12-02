//go:build !js

package mygo

import (
	"context"
	"fmt"
)

type pageService struct{}

func (pageService) Where(ctx context.Context) string {
	p := CallerPage(ctx)
	id := 0
	if v := p.WebView(); v != nil {
		id = v.w.id
	}
	return fmt.Sprintf("%d %d", CallerWindow(ctx).ID(), id)
}
