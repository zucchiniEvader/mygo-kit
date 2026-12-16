package gallery

import (
	"embed"

	"github.com/egoist/mygo/i18n"

	// What MyGo's own controls say in them.
	_ "github.com/egoist/mygo/locales/ja"
	_ "github.com/egoist/mygo/locales/zh-Hans"
	_ "github.com/egoist/mygo/locales/zh-Hant"
)

// The gallery itself is in English. It ships these languages to show what
// the kit says in them; choose one in its settings.

//go:embed *.json
var languages embed.FS

func init() {
	c, err := i18n.NewCatalog(languages, "en")
	if err != nil {
		panic(err)
	}
	i18n.Register(c)
}
