package main

import (
	"github.com/ebitengine/purego/objc"
	"github.com/hajimehoshi/ebiten/v2"
)

// Monitor initializes Ebitengine's desktop backend on the main thread.
// Setting the Dock icon before AppKit finishes launching loses the change.
func setAppIcon() {
	if ebiten.Monitor() == nil {
		return
	}
	pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(objc.RegisterName("new"))
	defer pool.Send(objc.RegisterName("drain"))

	data := objc.ID(objc.GetClass("NSData")).Send(objc.RegisterName("dataWithBytes:length:"), &iconPNG[0], len(iconPNG))
	image := objc.ID(objc.GetClass("NSImage")).Send(objc.RegisterName("alloc")).Send(objc.RegisterName("initWithData:"), data)
	if image != 0 {
		defer image.Send(objc.RegisterName("release"))
		app := objc.ID(objc.GetClass("NSApplication")).Send(objc.RegisterName("sharedApplication"))
		app.Send(objc.RegisterName("setApplicationIconImage:"), image)
	}
}
