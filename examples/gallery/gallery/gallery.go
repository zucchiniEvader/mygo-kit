// Package gallery shows every component of the kit.
package gallery

import (
	"cmp"
	"fmt"
	"runtime"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	kit "github.com/zucchiniEvader/mygo-kit"
)

type file struct {
	name, kind string
	size       int
	kids       []*file
}

// App is the state of the gallery.
type App struct {
	Nav        *kit.Navigation
	Page       *ui.Signal[string]
	Appearance *ui.Signal[kit.Appearance]
	Settings   *kit.SettingsWindow
	setup      *kit.Questions
	result     *ui.Signal[string]

	ctx *ui.Context

	details, answering, configuring                                    *ui.Signal[bool]
	said                                                               *ui.Signal[[]*says]
	message, release                                                   *ui.Signal[string]
	wifi, sync, check, check2, sheet, confirm, remove, popover, banner *ui.Signal[bool]
	name, password, query, notes, fileID, tableID, formatter           *ui.Signal[string]
	volume, count                                                      *ui.Signal[float64]
	view, quality, when                                                *ui.Signal[string]
	clicks                                                             *ui.Signal[int]
	order                                                              *ui.Signal[ui.SortOrder]

	papers           *ui.Signal[[]*note]
	naming, deleting *ui.Signal[*note]
}

// New returns the gallery's state.
func New() *App {
	a := &App{
		Page: ui.NewSignal("buttons"), Appearance: ui.NewSignal(kit.Automatic),
		said:    ui.NewSignalFunc([]*says{}, nil),
		details: ui.NewSignal(true), answering: ui.NewSignal(false), configuring: ui.NewSignal(false), message: ui.NewSignal(""), release: ui.NewSignal("merge"),
		wifi: ui.NewSignal(true), sync: ui.NewSignal(false), check: ui.NewSignal(true), check2: ui.NewSignal(false),
		sheet: ui.NewSignal(false), confirm: ui.NewSignal(false), remove: ui.NewSignal(false), popover: ui.NewSignal(false), banner: ui.NewSignal(true),
		name: ui.NewSignal(""), password: ui.NewSignal(""), query: ui.NewSignal(""), notes: ui.NewSignal(""),
		fileID: ui.NewSignal("main.go"), tableID: ui.NewSignal("go.mod"), formatter: ui.NewSignal(""),
		volume: ui.NewSignal(0.6), count: ui.NewSignal(3.0),
		view: ui.NewSignal("list"), quality: ui.NewSignal("high"), when: ui.NewSignal("daily"),
		clicks: ui.NewSignal(0), order: ui.NewSignal(ui.SortOrder{Column: "Name"}),
		papers: ui.NewSignalFunc([]*note{{name: "Shopping"}, {name: "Ideas"}}, nil), naming: ui.NewSignal[*note](nil), deleting: ui.NewSignal[*note](nil),
	}
	for i := range 8 {
		a.say(i%2 == 0, []string{"Does it follow the end?", "It does, until you scroll away from it."}[i%2])
	}
	a.Settings = a.settingsWindow()
	a.result = ui.NewSignal("")
	a.setup = newSetup(a.result)
	a.Nav = kit.NewNavigation("Components", a.Page, a.groups, a.content)
	a.Nav.Subtitle = func(string) string { return "mygo-kit" }
	a.Nav.Tools = []func(string){a.tools}
	a.Nav.Inspector = a.inspector
	a.Nav.Search = ui.NewSignal("")
	a.Nav.SidebarTop = func() {
		kit.SidebarButton("arrow.right.circle", "Next Component", nil, a.next)
		if kit.Current().Touch {
			// A phone has no menu bar to open them from.
			kit.SidebarButton("gearshape", "Settings", nil, func() { a.configuring.Set(true) })
		}
	}
	return a
}

// next opens the component after the one shown.
func (a *App) next() {
	var ids []string
	for _, g := range a.groups() {
		for _, it := range g.Items {
			ids = append(ids, it.ID)
		}
	}
	a.Nav.Open(ids[(slices.Index(ids, a.Page.Peek())+1)%len(ids)])
}

func (a *App) groups() []kit.Group {
	return []kit.Group{
		{Title: "Controls", Items: []kit.Item{
			{ID: "buttons", Label: "Buttons", Icon: "button.programmable", Badge: func() string {
				if n := a.clicks.Get(); n > 0 {
					return fmt.Sprint(n)
				}
				return ""
			}},
			{ID: "inputs", Label: "Text Input", Icon: "character.cursor.ibeam"},
			{ID: "selection", Label: "Selection", Icon: "switch.2"},
		}},
		{Title: "Content", Items: []kit.Item{
			{ID: "chat", Label: "Chat", Icon: "bubble.left.and.bubble.right"},
			{ID: "questions", Label: "Questions", Icon: "questionmark.bubble"},
			{ID: "table", Label: "Table", Icon: "tablecells"},
			{ID: "tree", Label: "Tree", Icon: "folder"},
			{ID: "display", Label: "Display", Icon: "chart.bar"},
			{ID: "empty", Label: "Empty State", Icon: "tray"},
		}},
		{Title: "Presentation", Items: []kit.Item{
			{ID: "overlays", Label: "Overlays", Icon: "rectangle.on.rectangle"},
		}},
	}
}

// View is the main window's.
func (a *App) View() {
	kit.SetupWith(a.Appearance)
	a.ctx = ui.Current()
	a.overlays()
	a.aboutPapers()
	a.Nav.View()
}

func (a *App) tools(string) {
	kit.IconButton("circle.lefthalf.filled", "Switch Appearance", func() {
		if a.Appearance.Peek() == kit.Dark {
			a.Appearance.Set(kit.Light)
		} else {
			a.Appearance.Set(kit.Dark)
		}
	})
	if !kit.Current().Touch {
		kit.IconButton("sidebar.trailing", "Toggle Inspector", func() { a.Nav.InspectorShown.Set(!a.Nav.InspectorShown.Peek()) })
	}
}

func (a *App) inspector(id string) {
	kit.Section("Component", func() {
		kit.ValueRow("Page", id)
		kit.ValueRow("Design", kit.Current().Name)
		kit.ValueRow("Clicks", func() string { return fmt.Sprint(a.clicks.Get()) })
	})
}

func (a *App) click() { a.clicks.Set(a.clicks.Peek() + 1) }

var wrap = s.Of(s.Width(s.Fill), s.Gap(10), s.Wrap(true), s.Align(s.Center))

func (a *App) content(id string) {
	switch id {
	case "buttons":
		kit.Form(a.buttons)
	case "inputs":
		kit.Form(a.inputs)
	case "selection":
		kit.Form(a.selection)
	case "chat":
		a.chat()
	case "questions":
		kit.Form(a.questions)
	case "table":
		kit.Frame(a.table)
	case "tree":
		kit.Frame(a.tree)
	case "display":
		kit.Form(a.display)
	case "empty":
		kit.Frame(func() {
			kit.Empty(kit.EmptyOptions{Icon: "tray", Title: "No Messages", Message: "Messages you get show here.", Action: "Check Again", OnAction: a.click})
		})
	case "overlays":
		kit.Form(a.launchers)
	}
}

func (a *App) questions() {
	kit.SectionWith(kit.SectionOptions{Title: "A new project", Footer: "One question at a time, answered together at the end."}, func() {
		kit.CustomRow(func() { a.setup.View() })
	})
	ui.Show(func() bool { return a.result.Get() != "" }, func() {
		kit.Section("Answered", func() { kit.CustomRow(func() { kit.Body(a.result) }) })
	}, nil)
}

func newSetup(result *ui.Signal[string]) *kit.Questions {
	q := kit.NewQuestions(
		kit.Question{ID: "kind", Text: "What is it for?", Required: true, Words: true, Choices: []kit.Choice[string]{
			{Value: "app", Label: "An app with windows", Note: "Recommended"}, {Value: "tool", Label: "A tool for the terminal"}, {Value: "library", Label: "A library for others"}}},
		kit.Question{ID: "systems", Text: "Where does it run?", Several: true, Choices: []kit.Choice[string]{
			{Value: "macos", Label: "macOS"}, {Value: "ios", Label: "iOS"}, {Value: "windows", Label: "Windows"}}},
		kit.Question{ID: "more", Text: "Anything else to know?", Words: true, Lines: true, Placeholder: "Optional"},
	)
	q.OnAnswer = func(all []kit.Answer) {
		var out []string
		for _, v := range all {
			out = append(out, v.Question+": "+strings.Join(append(v.Choices, v.Text), " "))
		}
		result.Set(strings.Join(out, "\n"))
	}
	q.OnSkip = func() { result.Set("Skipped") }
	return q
}

// says is a message of the chat.
type says struct {
	id   int
	mine bool
	text string
	open *ui.Signal[bool]
}

func (a *App) say(mine bool, text string) {
	a.said.Set(append(slices.Clip(a.said.Peek()), &says{len(a.said.Peek()), mine, text, ui.NewSignal(false)}))
}

func (a *App) chat() {
	kit.Chat(a.said, func(m *says) int { return m.id }, func(m *says) {
		if m.mine {
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
				ui.Box().Style(s.Padding(8, 14), s.Radius(17), s.Background(kit.Current().Colors.Card), s.MaxWidth(s.Percent(80))).Children(func() { kit.Body(m.text) })
			})
			return
		}
		kit.Body(m.text)
		kit.Disclosure("Details", m.open, func() { kit.CodeBox("Command", "go test ./...") })
	}, kit.ChatOptions{
		Empty: func() {
			kit.Empty(kit.EmptyOptions{Icon: "bubble.left.and.bubble.right", Title: "No Messages", Message: "Write one to begin."}).Style(s.Grow(0))
		},
		Foot: func() {
			kit.Composer(a.message, kit.ComposerOptions{
				Placeholder: func() string { return "Write a message…" },
				OnSend: func() {
					a.say(true, a.message.Peek())
					a.message.Set("")
					a.say(false, fmt.Sprintf("That was message %d.", len(a.said.Peek())/2+1))
				},
			})
		},
	})
}

func (a *App) buttons() {
	kit.SectionWith(kit.SectionOptions{Title: "Kinds", Footer: "One prominent button a view: what the user most likely wants."}, func() {
		kit.CustomRow(func() {
			ui.Row().Style(wrap).Children(func() {
				kit.Button("Bordered", a.click)
				kit.ButtonWith("Prominent", kit.ButtonOptions{Kind: kit.Prominent}, a.click)
				kit.ButtonWith("Delete", kit.ButtonOptions{Kind: kit.Destructive, Icon: "trash"}, a.click)
				kit.ButtonWith("Plain", kit.ButtonOptions{Kind: kit.Plain}, a.click)
				kit.Button("Disabled", a.click).Disabled(true)
			})
		})
	})
	kit.Section("Icons and Menus", func() {
		kit.CustomRow(func() {
			ui.Row().Style(wrap).Children(func() {
				kit.IconButton("square.and.arrow.up", "Share", a.click)
				kit.IconButton("heart", "Like", a.click)
				kit.RoundButton("arrow.up", "Upload", a.click)
				kit.MenuButton("Add", func(m *ui.Menu) {
					m.Item("File").OnClick(a.click)
					m.Item("Folder").OnClick(a.click)
				})
				kit.ToolGroup(func() {
					kit.IconButton("bold", "Bold", a.click)
					kit.IconButton("italic", "Italic", a.click)
					kit.IconButton("underline", "Underline", a.click)
				})
			})
		})
	})
	kit.ButtonWith("Continue", kit.ButtonOptions{Kind: kit.Prominent, Large: true, Fill: true}, a.click)
}

func (a *App) inputs() {
	padded := func(fn func()) { kit.CustomRow(fn) }
	kit.SearchField(a.query, "Search")
	kit.Section("Account", func() {
		padded(func() { kit.TextField(a.name, "Name") })
		padded(func() { kit.SecureField(a.password, "Password") })
	})
	kit.SectionWith(kit.SectionOptions{Title: "Notes", Footer: "Grows from three lines to eight."}, func() {
		padded(func() { kit.TextArea(a.notes, "What happened?", 3, 8) })
	})
	kit.Composer(a.message, kit.ComposerOptions{
		Placeholder: func() string { return "Write a message…" },
		OnSend: func() {
			a.message.Set("")
			a.answering.Set(true)
		},
		Busy: a.answering.Get, OnStop: func() { a.answering.Set(false) },
		Tools: func() {
			say := func() string {
				i := slices.IndexFunc(qualities, func(q kit.Option[string]) bool { return q.Value == a.quality.Get() })
				return qualities[i].Label
			}
			kit.MenuButtonWith(say, kit.ButtonOptions{Kind: kit.Plain}, func(m *ui.Menu) {
				for _, q := range qualities {
					m.Item(q.Label).Checked(q.Value == a.quality.Peek()).OnClick(func() { a.quality.Set(q.Value) })
				}
			})
		},
		Tray: func() { kit.Footnote("Goes to everyone in the project.").Style(s.Padding(2, 10)) },
	})
	kit.Section("Numbers", func() {
		kit.Row("Copies", func() {
			kit.Secondary(func() string { return fmt.Sprint(int(a.count.Get())) })
			kit.Stepper(a.count, 0, 10, 1, "Copies")
		})
		kit.Row("Volume", func() { kit.Slider(a.volume, 0, 1, "Volume") })
	})
}

var qualities = []kit.Option[string]{{Value: "low", Label: "Low"}, {Value: "medium", Label: "Medium"}, {Value: "high", Label: "High"}}

func (a *App) selection() {
	kit.Section("", func() {
		kit.RowWith(kit.RowOptions{Title: "Wi-Fi", Icon: "wifi", Trailing: func() { kit.Toggle(a.wifi, "Wi-Fi") }})
		kit.RowWith(kit.RowOptions{Title: "iCloud Sync", Subtitle: "Keeps notes on all devices", Icon: "icloud", IconColor: s.Palette.Success,
			Trailing: func() { kit.Toggle(a.sync, "iCloud Sync") }})
		kit.Row("Quality", func() { kit.Picker("Quality", a.quality, qualities...) })
	})
	kit.Section("Segments", func() {
		kit.CustomRow(func() {
			kit.Segments("View", a.view, kit.Option[string]{Value: "icons", Label: "Icons"}, kit.Option[string]{Value: "list", Label: "List"}, kit.Option[string]{Value: "columns", Label: "Columns"})
		})
	})
	kit.Section("Checkboxes", func() {
		kit.CustomRow(func() { kit.Checkbox(a.check, "Show line numbers") })
		kit.CustomRow(func() { kit.Checkbox(a.check2, "Wrap lines") })
	})
	kit.Section("Back Up", func() {
		kit.CustomRow(func() {
			kit.Radios("Back Up", a.when, kit.Option[string]{Value: "hourly", Label: "Every hour"}, kit.Option[string]{Value: "daily", Label: "Every day"}, kit.Option[string]{Value: "never", Label: "Never"}).
				Style(s.Width(s.Fill))
		})
	})
	kit.Section("Rows to Choose", func() {
		kit.CustomRow(func() {
			kit.Choices("Release", a.release,
				kit.Choice[string]{Value: "merge", Label: "As soon as a change is merged, with notes made from its description", Note: "Recommended"},
				kit.Choice[string]{Value: "ask", Label: "After someone has looked at it"})
		})
		kit.CustomRow(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
				kit.CheckRow(a.check, "macOS", "")
				kit.CheckRow(a.check2, "iOS", "Beta")
			})
		})
	})
}

var files = []*file{
	{name: "go.mod", kind: "Go Module", size: 412},
	{name: "main.go", kind: "Go Source", size: 2310},
	{name: "README.md", kind: "Markdown", size: 5120},
	{name: "theme.go", kind: "Go Source", size: 3480},
	{name: "view.go", kind: "Go Source", size: 18200},
}

var folders = []*file{
	{name: "cmd", kids: []*file{{name: "main.go"}, {name: "flags.go"}}},
	{name: "internal", kids: []*file{{name: "app", kids: []*file{{name: "view.go"}, {name: "state.go"}}}, {name: "oi", kids: []*file{{name: "client.go"}}}}},
	{name: "go.mod"}, {name: "README.md"},
}

func name(f *file) string { return f.name }

func (a *App) table() {
	sorted := ui.NewMemoFunc(func() []*file {
		o := a.order.Get()
		out := slices.Clone(files)
		slices.SortFunc(out, func(x, y *file) int {
			c := cmp.Compare(x.name, y.name)
			switch o.Column {
			case "Kind":
				c = cmp.Or(cmp.Compare(x.kind, y.kind), c)
			case "Size":
				c = cmp.Compare(x.size, y.size)
			}
			if o.Descending {
				c = -c
			}
			return c
		})
		return out
	}, slices.Equal)
	cols := []ui.TableColumn{{Title: "Name", Sortable: true}, {Title: "Kind", Width: 110, Sortable: true}, {Title: "Size", Width: 80, Align: s.End, Sortable: true}}
	kit.Table(sorted, name, name, a.tableID, cols, func(f *file, col int) {
		switch col {
		case 0:
			ui.Text(f.name).Style(s.SingleLine(true))
		case 1:
			ui.Text(f.kind).Style(s.SingleLine(true))
		case 2:
			ui.Text(fmt.Sprintf("%.1f KB", float64(f.size)/1000)).Style(s.SingleLine(true))
		}
	}).Sort(a.order).Label("Files")
}

func (a *App) tree() {
	open := ui.NewSet("internal", "app")
	kit.Tree(folders, name, name, func(f *file) []*file { return f.kids }, a.fileID, func(f *file) {
		icon, color := "doc.text", s.Palette.TextMuted
		if f.kids != nil {
			icon, color = "folder.fill", s.Palette.Accent
		}
		ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
			kit.Icon(icon, 16, color)
			ui.Text(f.name).Style(s.SingleLine(true))
		})
	}).Expanded(open).Label("Project")
}

func (a *App) display() {
	ui.Show(a.banner, func() {
		kit.Banner(kit.BannerOptions{Tone: kit.Warning, Message: "An update is ready to install.", Action: "Restart", OnAction: a.click, OnClose: func() { a.banner.Set(false) }})
	}, nil)
	kit.Section("Progress", func() {
		kit.CustomRow(func() { kit.Progress(a.volume, "Copying") })
		kit.CustomRow(func() { kit.Progress(-1, "Connecting") })
		kit.Row("Indexing", func() { kit.Spinner("Indexing") })
	})
	kit.Section("Badges", func() {
		kit.CustomRow(func() {
			ui.Row().Style(wrap).Children(func() {
				kit.Badge("12", s.Color{})
				kit.Badge("New", s.Palette.Accent)
				kit.Badge("Passed", s.Palette.Success)
				kit.Badge("Failed", s.Palette.Danger)
			})
		})
	})
	kit.Section("Code", func() {
		kit.Row("Tests", func() {
			kit.Dot(s.Palette.Success)
			kit.Secondary("Passed")
		})
		kit.CustomRow(func() { kit.CodeBox("Command", "go vet ./...\ngo test -race ./...") })
		kit.CustomRow(func() {
			kit.Diff("hello.go", "@@ -1,3 +1,3 @@\n func main() {\n-\tprintln(\"hi\")\n+\tprintln(\"hello\")\n }")
		})
		kit.CustomRow(func() {
			kit.Disclosure("Details", a.details, func() { kit.Footnote("Shows while it is open.") })
		})
	})
	kit.Card(func() {
		kit.Title("Card")
		kit.Body("Sets content apart from what is around it.")
		kit.Footnote("Footnote text")
	})
}

func (a *App) launchers() {
	row := func(title, sub string, open func()) {
		kit.RowWith(kit.RowOptions{Title: title, Subtitle: sub, Disclosure: true, OnClick: open})
	}
	kit.Section("Dialogs", func() {
		row("Sheet", "Asks for something", func() { a.sheet.Set(true) })
		row("Confirm", "Asks before something happens", func() { a.confirm.Set(true) })
		row("Confirm Deleting", "Return does not choose it", func() { a.remove.Set(true) })
	})
	kit.SectionWith(kit.SectionOptions{Title: "About an Item", Footer: "SheetFor and ConfirmFor show while a signal holds one."}, func() {
		ui.Dynamic(func() {
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				for _, n := range a.papers.Get() {
					kit.Row(n.name, func() {
						kit.WithMenu(kit.SmallIconButton("ellipsis", "More for "+n.name, nil), func(m *ui.Menu) {
							m.Item("Rename…").OnClick(func() {
								a.name.Set(n.name)
								a.naming.Set(n)
							})
							m.Separator()
							m.Item("Delete…").Danger().OnClick(func() { a.deleting.Set(n) })
						})
					})
				}
			})
		})
	})
	kit.Section("Notices", func() {
		row("Success", "", func() { kit.Notify(a.ctx, kit.Notice{Tone: kit.Success, Message: "Saved"}) })
		row("With Action", "", func() {
			kit.Notify(a.ctx, kit.Notice{Message: "Moved to Trash", Action: "Undo", OnAction: a.click})
		})
	})
	kit.Section("Beside an Element", func() {
		kit.Row("Popover", func() {
			anchor := kit.Button("Show", func() { a.popover.Set(!a.popover.Peek()) })
			kit.Popover(anchor, a.popover, func() {
				kit.Headline("Popover")
				kit.Secondary("A press outside closes it.")
			})
		})
	})
}

func (a *App) overlays() {
	if kit.Current().Touch {
		kit.Sheet(a.configuring, kit.SheetOptions{Title: "Settings", Detents: []float32{0.92}}, func() {
			for _, p := range a.Settings.Panes {
				p.Content()
			}
		})
	}
	// A drag to dismiss and Cancel both discard the draft.
	name, sync, quality := ui.NewSignal(""), ui.NewSignal(false), ui.NewSignal("")
	ui.Watch(a.sheet.Get, func(open, _ bool) {
		if open {
			name.Set("")
			sync.Set(a.sync.Peek())
			quality.Set(a.quality.Peek())
		}
	})
	kit.Sheet(a.sheet, kit.SheetOptions{
		Title: "New Note", Cancel: true, Ready: func() bool { return strings.TrimSpace(name.Get()) != "" }, OnDone: func() {
			n := &note{name: strings.TrimSpace(name.Peek()), sync: sync.Peek(), quality: quality.Peek()}
			a.papers.Set(append(slices.Clone(a.papers.Peek()), n))
		},
	}, func() {
		kit.TextField(name, "Name")
		kit.Section("", func() {
			kit.Row("iCloud Sync", func() { kit.Toggle(sync, "iCloud Sync") })
			kit.Row("Quality", func() { kit.Picker("Quality", quality, qualities...) })
		})
	})
	kit.Confirm(a.confirm, kit.ConfirmOptions{Title: "Send the report now?", Message: "Three people will get it.", Action: "Send", OnAction: a.click})
	kit.Confirm(a.remove, kit.ConfirmOptions{Title: "Delete “Notes”?", Message: "You can’t undo this.", Action: "Delete", Destructive: true, OnAction: a.click})
}

// note is one to rename and delete.
type note struct {
	name, quality string
	sync          bool
}

// aboutPapers are the sheet and the question about one of the notes.
func (a *App) aboutPapers() {
	kit.SheetFor(a.naming, func(n *note) kit.SheetOptions {
		return kit.SheetOptions{
			Title: "Rename “" + n.name + "”", Width: 360, Detents: []float32{0.6},
			Done: "Rename", Cancel: true, Ready: func() bool { return a.name.Get() != "" },
			OnDone: func() {
				a.papers.Update(func(list []*note) []*note {
					list = slices.Clone(list)
					renamed := *n
					renamed.name = a.name.Peek()
					list[slices.Index(list, n)] = &renamed
					return list
				})
			},
		}
	}, func(*note) { kit.TextField(a.name, "Name").AutoFocus() })
	kit.ConfirmFor(a.deleting, func(n *note) kit.ConfirmOptions {
		return kit.ConfirmOptions{
			Title: "Delete “" + n.name + "”?", Message: "You can’t undo this.", Action: "Delete", Destructive: true,
			OnAction: func() {
				a.papers.Update(func(list []*note) []*note {
					return slices.DeleteFunc(slices.Clone(list), func(x *note) bool { return x == n })
				})
			},
		}
	})
}

func (a *App) settingsWindow() *kit.SettingsWindow {
	return &kit.SettingsWindow{Appearance: a.Appearance, Panes: []kit.Pane{
		{ID: "general", Label: "General", Icon: "gearshape", Content: func() {
			kit.Section("", func() {
				kit.Row("Appearance", func() { kit.AppearancePicker(a.Appearance) })
				kit.Row("Language", func() { kit.LanguagePicker() })
			})
			kit.SectionWith(kit.SectionOptions{Title: "Editor", Footer: "Runs as a file is saved."}, func() {
				kit.Row("Show line numbers", func() { kit.Toggle(a.check, "Show line numbers") })
				kit.RowWith(kit.RowOptions{Title: "Formatter", Detail: func() string {
					if p := a.formatter.Get(); p != "" {
						return p
					}
					return "The one of the project"
				}, Trailing: func() { kit.PathField("Formatter", a.formatter, kit.PathOptions{}) }})
			})
		}},
		{ID: "network", Label: "Network", Icon: "network", Content: func() {
			kit.Section("", func() { kit.Row("Wi-Fi", func() { kit.Toggle(a.wifi, "Wi-Fi") }) })
		}},
	}}
}

// Menu is the app's menu bar.
func (a *App) Menu() *mygo.Menu {
	do := func(fn func()) func(*mygo.MenuItem, *mygo.Window) {
		return func(*mygo.MenuItem, *mygo.Window) { fn() }
	}
	file := []*mygo.MenuItem{{Role: mygo.RoleClose}}
	if runtime.GOOS != "darwin" {
		file = append([]*mygo.MenuItem{a.Settings.MenuItem(), mygo.Separator()}, file...)
	}
	return mygo.NewMenu([]*mygo.MenuItem{
		a.Settings.AppMenu(),
		{Label: "File", Submenu: file},
		{Role: mygo.RoleEditMenu},
		{Label: "View", Submenu: []*mygo.MenuItem{
			{Label: "Toggle Sidebar", Accelerator: "Ctrl+Cmd+S", Click: do(a.Nav.ToggleSidebar)},
			{Label: "Find Component", Accelerator: "CmdOrCtrl+F", Click: do(a.Nav.FocusSearch)},
			mygo.Separator(),
			{Role: mygo.RoleToggleFullScreen},
		}},
		{Role: mygo.RoleWindowMenu},
	})
}
