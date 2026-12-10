# statusbutton

`StatusButton` tells a state of the app in words, with a bubble on its top-end corner, and opens what explains it.
It shows only while there is something to say: an empty `Label` hides it.

```go
&statusbutton.StatusButton{Label: words, Detail: sentence, Badge: &countbadge.CountBadge{…}, OnClick: tray.Open}
```

It knows nothing of what the state is.
