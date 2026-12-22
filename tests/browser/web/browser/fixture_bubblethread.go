package main

import (
	"webtyp.com/components/bubblethread"
	. "webtyp.com/dom"
	"webtyp.com/js"
)

func init() {
	fixtures["bubblethread"] = func(log func(string)) Component {
		bt := &bubblethread.BubbleThread{ReadLabel: "Leído"}
		bt.SetBubbles([]bubblethread.Bubble{{ID: "m1", Body: "Hello", Time: "10:00", Author: "Alice"}})
		// appendBubble("<id>"): a message arrives after the thread is on the page.
		js.Global().Set("appendBubble", js.FuncOf(func(this js.Value, args []js.Value) any {
			bt.Append(bubblethread.Bubble{ID: args[0].String(), Body: "Hi Alice", Time: "10:01", Mine: true})
			return nil
		}))
		return bt
	}
}
