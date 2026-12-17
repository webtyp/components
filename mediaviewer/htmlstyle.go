package mediaviewer

// liftStyles takes the <style> elements out of an HTML document and returns the document without them and their CSS
// joined. The viewer shows the document in a blob: frame that inherits the app's style-src 'self': a <style> there is
// blocked and reported in the console each time the document is drawn, while the same CSS applied through CSSOM
// (dom Reference.FitFrame) is allowed. The document a module prints or sends keeps its <style>; only what the viewer
// puts on screen loses it.
func liftStyles(doc []byte) (withoutStyles []byte, css string) {
	const open, close = "<style", "</style>"
	out := make([]byte, 0, len(doc))
	for i := 0; i < len(doc); {
		start := indexFrom(doc, open, i)
		if start < 0 {
			out = append(out, doc[i:]...)
			break
		}
		bodyStart := indexFrom(doc, ">", start)
		end := indexFrom(doc, close, bodyStart+1)
		if bodyStart < 0 || end < 0 {
			out = append(out, doc[i:]...)
			break
		}
		out = append(out, doc[i:start]...)
		css += string(doc[bodyStart+1 : end])
		i = end + len(close)
	}
	return out, css
}

// indexFrom is the index of sub in doc at or after from, or -1.
func indexFrom(doc []byte, sub string, from int) int {
	if from < 0 {
		return -1
	}
	for i := from; i+len(sub) <= len(doc); i++ {
		if string(doc[i:i+len(sub)]) == sub {
			return i
		}
	}
	return -1
}
