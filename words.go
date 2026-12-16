package kit

import (
	"embed"
	"io/fs"

	"github.com/egoist/mygo/i18n"
)

// What the kit says itself, as on the button that closes a sheet, is in
// the language the app shows: English, Simplified and Traditional Chinese
// and Japanese, as MyGo's own controls. An app changes a message, or gives
// it another language, with the key "kit.<name>" in its catalogs.

//go:embed locales/*.json
var locales embed.FS

var words = func() *i18n.Catalog {
	dir, err := fs.Sub(locales, "locales")
	if err != nil {
		panic(err)
	}
	c, err := i18n.NewLibraryCatalog(dir, "en", "kit")
	if err != nil {
		panic(err)
	}
	return c
}()

// say returns the message key. What a view shows of it follows the app's
// language.
func say(key string) string {
	return i18n.Say(func(locale string) string { return words.Format(locale, key, nil) })
}

// sayWith is say for a message with values in it, each given after its name.
func sayWith(key string, values ...any) string {
	args := map[string]any{}
	for i := 0; i+1 < len(values); i += 2 {
		args[values[i].(string)] = values[i+1]
	}
	return i18n.Say(func(locale string) string { return words.Format(locale, key, args) })
}
