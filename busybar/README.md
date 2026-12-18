# BusyBar

The app's one waiting indicator: a thin stripe that sweeps along the top edge of the screen, above everything, while
something is in flight. It does not take clicks and takes no room in the layout.

## Usage

```go
import (
	"webtyp.com/components/busybar"
	"webtyp.com/rpc"
)

bar := &busybar.BusyBar{}
root.Child(bar)
rpc.WatchInFlight(bar.Track) // every Caller request, one place
```

## Behaviour

- `Track(waits, heavy)` says how many waits are open and whether a big answer is being read (the screen is about to block). Zero waits means none.
- Appears only after **150 ms** of waiting: a quick answer never flashes the bar. With `heavy` it appears at once.
- It leaves the moment the last wait ends: what it shows is the real wait, never longer.
- Marks itself `data-busy` while shown; `prefers-reduced-motion` stops the sweep.
- `aria-hidden`: it is a visual cue; the screens keep their own text for screen readers.
