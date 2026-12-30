package buildassets

import "webtyp.com/js"

// RenderJS returns the popover fallback: a browser without the popover API (Chrome and Edge before 114; Windows 8.1 stops
// at 109) ignores the attribute and drew every panel open at once. It does what the browser would: hidden until
// its button is pressed, one open at a time, closed by Esc, by a press outside, by a scroll of the page and by its own items, with the
// focus back on the button. With the API present it does nothing.
//
// The style goes through CSSOM because the app's Content-Security-Policy refuses inline styles.
func RenderJS() []*js.Script {
	return []*js.Script{{Content: `(function() {
	if ('popover' in HTMLElement.prototype || window.__popoverFallback) return;
	window.__popoverFallback = true;

	var sheet = new CSSStyleSheet();
	sheet.replaceSync('[popover]:not([data-popover-open]){display:none!important}' +
		'[popover][data-popover-open]{position:fixed!important;z-index:2147483647;width:max-content}' +
		'[data-popover-over]{z-index:2147483647!important}');
	document.adoptedStyleSheets = Array.prototype.slice.call(document.adoptedStyleSheets).concat(sheet);

	var panel = null, button = null, raised = [];
	var grows = new ResizeObserver(place); // what the panel shows may arrive after it opened

	function close(refocus) {
		if (!panel) return;
		grows.disconnect();
		panel.removeAttribute('data-popover-open');
		raised.forEach(function(el) { el.removeAttribute('data-popover-over'); });
		raised = [];
		if (refocus && button.isConnected) button.focus({preventScroll: true});
		panel = button = null;
	}

	function open(target, opener) {
		close(false);
		panel = target;
		button = opener;
		panel.setAttribute('data-popover-open', '');
		// There is no top layer here: a layer the panel sits in (a label on the edge of its row) would keep it under its
		// neighbours of the same level, so those layers go up with it.
		for (var el = panel.parentElement; el; el = el.parentElement) {
			if (getComputedStyle(el).zIndex !== 'auto') raised.push(el);
		}
		raised.forEach(function(el) { el.setAttribute('data-popover-over', ''); });
		grows.observe(panel);
		place();
	}

	function place() {
		if (!panel) return;
		var from = button.getBoundingClientRect(), size = panel.getBoundingClientRect();
		var top = from.bottom;
		if (top + size.height > window.innerHeight) top = Math.max(0, from.top - size.height);
		panel.style.top = top + 'px';
		panel.style.left = Math.max(0, from.right - size.width) + 'px';
	}

	// Capture: the control stops its click from reaching the row, so it never bubbles up to the document.
	document.addEventListener('click', function(e) {
		var opener = e.target.closest && e.target.closest('[popovertarget]');
		if (!opener) return;
		var target = document.getElementById(opener.getAttribute('popovertarget'));
		if (!target) return;
		if (opener.getAttribute('popovertargetaction') === 'hide' || target === panel) {
			close(true);
		} else {
			open(target, opener);
		}
	}, true);
	document.addEventListener('pointerdown', function(e) {
		if (panel && !panel.contains(e.target) && !button.contains(e.target)) close(false);
	}, true);
	document.addEventListener('keydown', function(e) {
		if (panel && e.key === 'Escape') close(true);
	}, true);
	document.addEventListener('scroll', function(e) {
		if (panel && !panel.contains(e.target)) close(false);
	}, true);
	window.addEventListener('resize', function() { close(false); });
})();`}}
}
