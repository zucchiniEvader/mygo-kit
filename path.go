package kit

import (
	"path/filepath"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PathOptions say what a PathField takes.
type PathOptions struct {
	// Directory has it take a folder rather than a file.
	Directory bool
	// Default says what there is while none is chosen, "Automatic" when
	// empty.
	Default string
}

// choosePaths asks for a file. Tests have their own.
var choosePaths = mygo.Dialog.Open

// PathField chooses a file or a folder in the system's dialog. It shows the
// name, and the whole path as its tip; "" is none.
func PathField(label string, path *ui.Signal[string], o PathOptions) ui.Element {
	d, c := Current(), ui.Current()
	if o.Default == "" {
		o.Default = say("automatic")
	}
	name := func() string {
		if p := path.Get(); p != "" {
			return filepath.Base(p)
		}
		return o.Default
	}
	ask := func() {
		dialog := mygo.OpenDialogOptions{Title: label, Directory: o.Directory, ShowHiddenFiles: !o.Directory}
		if p := path.Peek(); p != "" {
			dialog.DefaultPath = filepath.Dir(p)
		}
		if mygo.App.IsReady() {
			dialog.Parent = mygo.FocusedWindow()
		}
		go func() {
			if paths, err := choosePaths(dialog); err == nil && len(paths) > 0 {
				c.Post(func() { path.Set(paths[0]) })
			}
		}()
	}
	el := popUp(name, ButtonOptions{}, s.Palette.Text, func(m *ui.Menu) {
		now := path.Peek()
		m.Item(o.Default).Checked(now == "").OnClick(func() { path.Set("") })
		if now != "" {
			m.Item(filepath.Base(now)).Checked(true)
		}
		m.Separator()
		m.Item(say("choosePath")).OnClick(ask)
	}).Label(func() string { return label + ": " + name() }).Tooltip(path.Get)
	el.Style(s.MinWidth(0), s.MaxWidth(220))
	if d.Touch {
		return el.Style(s.TextColor(s.Palette.TextMuted)) // a row's value
	}
	return el.Style(s.Background(d.Colors.Fill))
}
