# LanguagePicker

The language choice of a page. Closed, a pill shows the language in effect
(«Español»); tapped, it unfolds the page's languages under it, each by its own
name, the app's own first. Choosing one keeps it as the person's language
(`preferences.Language`, [webtyp/preferences](https://github.com/webtyp/preferences))
and reloads the page in it; choosing the app's own language again keeps no
choice, so the page follows the app. Signed in, the choice follows the person
to any device.

It needs no configuration: the list is `lang.Offered()` — the app's default,
the languages it translates, and English. With one language it renders nothing.

```go
&languagepicker.LanguagePicker{}
```

`layout/platformd` already puts it in the user menu, beside the theme toggle;
an app does not wire it.
