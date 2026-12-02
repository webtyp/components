//go:build wasm

package targetlist

import "syscall/js"

func scrollRowIntoView(elID string) {
	if elID == "" {
		return
	}
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		return
	}
	el := doc.Call("getElementById", elID)
	if !el.Truthy() {
		return
	}
	opts := js.Global().Get("Object").New()
	opts.Set("block", "nearest")
	// Respect prefers-reduced-motion: avoid smooth scrolling when motion is reduced (D14).
	mq := js.Global().Call("matchMedia", "(prefers-reduced-motion: reduce)")
	if mq.Truthy() && mq.Get("matches").Bool() {
		opts.Set("behavior", "auto")
	} else {
		opts.Set("behavior", "smooth")
	}
	el.Call("scrollIntoView", opts)
}
