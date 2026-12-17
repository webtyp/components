# statusbutton

`StatusButton` tells a state of the app in words as an integrated pill with a severity dot and an optional inline counter, and opens what explains it when `OnClick` is set.
It shows only while there is something to say: an empty `Label` hides it.

```go
&statusbutton.StatusButton{Label: words, Detail: sentence, Count: n, Level: levelFn, OnClick: tray.Open}
```

It knows nothing of what the state is.
