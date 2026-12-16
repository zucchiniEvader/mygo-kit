package kit

import (
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
)

// Every language has every message, with the values of the English one.
func TestWords(t *testing.T) {
	entries, _ := fs.ReadDir(locales, "locales")
	if got := words.Languages(); len(got) != len(entries) || !slices.Contains(got, "zh-Hans") {
		t.Fatalf("languages %v of %d files", got, len(entries))
	}
	english, _ := fs.ReadFile(locales, "locales/en.json")
	values := regexp.MustCompile(`\{\w+\}`)
	for _, m := range regexp.MustCompile(`(?m)^  "(\w+)": "(.*)"`).FindAllStringSubmatch(string(english), -1) {
		for _, tag := range words.Languages() {
			if _, lang, ok := words.Message(tag, m[1]); !ok || lang != tag {
				t.Errorf("%s has no %s", tag, m[1])
				continue
			}
			args := map[string]any{}
			for _, v := range values.FindAllString(m[2], -1) {
				args[strings.Trim(v, "{}")] = "<" + v + ">"
			}
			for name, v := range args {
				if got := words.Format(tag, m[1], args); !strings.Contains(got, v.(string)) {
					t.Errorf("%s: %s does not say %s: %q", tag, m[1], name, got)
				}
			}
		}
	}
}

// shipped is the catalog of an app in two languages, which a language
// changing takes. It says one of the kit's messages its own way.
func shipped(t *testing.T) {
	t.Helper()
	c, err := i18n.NewCatalog(fstest.MapFS{
		"en.json":      {Data: []byte(`{"name": "App"}`)},
		"zh-Hans.json": {Data: []byte(`{"name": "应用", "kit.close": "知道了"}`)},
	}, "en")
	if err != nil {
		t.Fatal(err)
	}
	i18n.Register(c)
}

// The kit's controls follow the language while they show.
func TestLanguage(t *testing.T) {
	shipped(t)
	each(t, func(t *testing.T) {
		text, n := ui.NewSignal(""), ui.NewSignal(1.0)
		tt := show(t, 500, 400, func() {
			Composer(text, ComposerOptions{OnSend: func() {}}).Focus()
			Banner(BannerOptions{Message: "Hi", OnClose: func() {}})
			Stepper(n, 0, 2, 1, "Copies")
		})
		has := func(names ...string) {
			t.Helper()
			for _, name := range names {
				if _, ok := tt.Find(name); !ok {
					t.Errorf("no %q", name)
				}
			}
		}
		has("Send", "Message", "Close")
		tt.Type("Draft")
		tt.SetLocale("zh-Hans")
		t.Cleanup(func() { tt.SetLocale("") })
		has("发送", "消息", "知道了")
		if Current().Touch {
			has("增大Copies")
		}
		if text.Peek() != "Draft" || !tt.Focused("消息") {
			t.Errorf("the draft is %q, the field has the focus: %v", text.Peek(), tt.Focused("消息"))
		}
	})
}
