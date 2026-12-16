package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// choice tells how the chosen row of a list looks. The accent shows only
// while the keys move the choice; a row the pointer chose is gray, whether
// the list has the focus or not, so that nothing flashes as the focus goes
// from one list to the next.
type choice struct {
	focused, keyboard *ui.Signal[bool]
	active            ui.Reader[bool]
}

func newChoice() *choice {
	return &choice{focused: ui.NewSignal(false), keyboard: ui.NewSignal(false), active: ui.Current().WindowActive()}
}

// accent reports, tracked, whether the chosen row shows in the accent.
func (c *choice) accent() bool { return c.focused.Get() && c.keyboard.Get() && c.active.Get() }

// follow has el's keys and presses say how its rows were chosen.
func (c *choice) follow(el ui.Element) {
	el.OnFocus(func(on bool) {
		c.focused.Set(on)
		if !on {
			c.keyboard.Set(false)
		}
	})
	el.OnKey(func(k ui.KeyEvent) bool {
		switch k.Key {
		case ui.KeyUp, ui.KeyDown, ui.KeyHome, ui.KeyEnd, ui.KeyLeft, ui.KeyRight, ui.KeyEnter:
			c.keyboard.Set(true)
		}
		return false // the list's own keys
	})
	el.OnPressInside(func() { c.keyboard.Set(false) })
}

// room makes a MyGo list with make, whose chosen rows are painted in the
// Inverse of a theme around it: the accent or the gray, as c says.
func (c *choice) room(make func()) ui.Element {
	win, d := ui.Current(), Current()
	return ui.Themed(func() *ui.Theme {
		t := *win.Theme()
		if c.accent() {
			t.Inverse, t.InverseText = t.Accent, t.AccentText
		} else {
			t.Inverse, t.InverseText = d.Colors.Selected, t.Text
		}
		return &t
	}).Style(s.Background(s.Transparent), s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(make)
}

// List shows items in rows, of which selected is the chosen one. It fills
// the room its parent leaves and makes only the rows in view. label names
// an item for assistive technology and typing ahead.
func List[T any, K comparable, V ui.ListValue[T]](items V, key func(T) K, label func(T) string, selected *ui.Signal[K], row func(item T)) *ui.ListElement[T, K] {
	c, m := newChoice(), Current().Metrics
	var l *ui.ListElement[T, K]
	c.room(func() {
		l = ui.List(items, key, func(item T, _ ui.ListRow) { row(item) }).
			Select(selected).RowLabel(label).
			RowStyle(s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.MinHeight(m.SidebarRow), s.Padding(4, 10), s.Radius(m.RowRadius))).
			SelectionColor(s.Palette.Inverse).SelectionTextColor(s.Palette.InverseText).
			Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
		l.FocusRing(false)
		c.follow(l.Element)
	})
	return l
}

// Table shows items under a header of columns, which the user sorts,
// resizes and moves. cell makes what an item has in a column.
func Table[T any, K comparable, V ui.ListValue[T]](items V, key func(T) K, label func(T) string, selected *ui.Signal[K], columns []ui.TableColumn, cell func(item T, col int)) *ui.TableElement[T, K] {
	c, m := newChoice(), Current().Metrics
	var t *ui.TableElement[T, K]
	c.room(func() {
		t = ui.Table(items, key, columns, cell).Select(selected).RowLabel(label).RowHeight(m.SidebarRow).
			Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
		t.Rows.SelectionColor(s.Palette.Inverse).SelectionTextColor(s.Palette.InverseText)
		t.RoundRows() // after the colors, which start the rows' style over
		t.Rows.FocusRing(false)
		c.follow(t.Rows.Element)
	})
	return t
}

// Tree shows items and those inside them, as a file explorer does. An item
// whose children are nil has no arrow.
func Tree[T any, K comparable, V ui.ListValue[T]](roots V, key func(T) K, label func(T) string, children func(T) []T, selected *ui.Signal[K], row func(item T)) *ui.TreeElement[T, K] {
	c, m := newChoice(), Current().Metrics
	var t *ui.TreeElement[T, K]
	c.room(func() {
		t = ui.Tree(roots, key, children, func(item T, _ ui.TreeRow) { row(item) }).
			Select(selected).RowLabel(label).RowHeight(m.SidebarRow).
			Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
		t.SelectionColor(s.Palette.Inverse).SelectionTextColor(s.Palette.InverseText)
		t.FocusRing(false)
		c.follow(t.Element)
	})
	return t
}

// Item is a row of a SourceList.
type Item struct {
	ID, Label string
	// Icon is an SF Symbol.
	Icon string
	// Badge says a count at the row's end while it is not empty.
	Badge func() string
	// Trailing makes what else is at the row's end, as a dot for a state.
	Trailing func()
}

// Group is items under a title, which may be empty.
type Group struct {
	Title string
	Items []Item
	// Empty is what to say where there are no items.
	Empty string
}

// SourceList chooses what the rest of the window shows, as Finder's
// sidebar. It is one stop of Tab.
func SourceList(label string, selected *ui.Signal[string], groups func() []Group) ui.Element {
	return sourceList(label, selected, groups, nil)
}

func sourceList(label string, selected *ui.Signal[string], groups func() []Group, onOpen func(id string)) ui.Element {
	d, c := Current(), newChoice()
	m := d.Metrics
	rows := map[string]ui.Element{}
	open := func(id string) {
		selected.Set(id)
		if onOpen != nil {
			onOpen(id)
		}
	}

	list := ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).
		Role(ui.RoleListBox).Label(label).Focusable().FocusRing(false)
	c.follow(list)
	list.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 {
			return false
		}
		var ids []string
		at := -1
		for _, g := range ui.Untrack(groups) {
			for _, it := range g.Items {
				if it.ID == selected.Peek() {
					at = len(ids)
				}
				ids = append(ids, it.ID)
			}
		}
		to := at
		switch k.Key {
		case ui.KeyDown:
			to++
		case ui.KeyUp:
			to--
		case ui.KeyHome:
			to = 0
		case ui.KeyEnd:
			to = len(ids) - 1
		case ui.KeyEnter:
		default:
			return false
		}
		if len(ids) == 0 {
			return false
		}
		c.keyboard.Set(true)
		id := ids[min(max(to, 0), len(ids)-1)]
		if id != selected.Peek() {
			open(id)
		}
		if row, ok := rows[id]; ok && row.Valid() {
			row.ScrollIntoView(ui.ScrollIntoViewOptions{})
		}
		return true
	})

	item := func(it Item) {
		chosen := func() bool { return selected.Get() == it.ID }
		lit := func() bool { return chosen() && c.accent() }
		rows[it.ID] = ui.Row().Role(ui.RoleOption).Label(it.Label).AccessSelected(chosen).Style(
			s.Width(s.Fill), s.Align(s.Center), s.Gap(m.SidebarRow*0.28), s.MinHeight(m.SidebarRow), s.Padding(0, m.SidebarRow*0.28),
			s.Radius(m.RowRadius), s.NoShrink(true),
			s.Dynamic(func() s.Attr {
				switch {
				case lit():
					return s.Of(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
				case chosen():
					return s.Background(d.Colors.Selected)
				}
				return s.Attr{}
			}),
		).OnClick(func() {
			c.keyboard.Set(false)
			open(it.ID)
		}).Children(func() {
			quiet := func() s.Color {
				if lit() {
					return s.Palette.AccentText
				}
				return s.Palette.TextMuted
			}
			if it.Icon != "" {
				Icon(it.Icon, m.Icon+1, func() s.Color {
					if lit() {
						return s.Palette.AccentText
					}
					return s.Palette.Accent
				})
			}
			ui.Text(it.Label).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			if it.Badge != nil {
				ui.Text(it.Badge).Style(s.FontSize(d.Type.Footnote), s.TextColor(quiet))
			}
			if it.Trailing != nil {
				it.Trailing()
			}
		})
	}

	return list.Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(2, 10, 10), s.Gap(1)).Children(func() {
			ui.Dynamic(func() {
				clear(rows)
				for i, g := range groups() {
					if g.Title != "" {
						top := float32(12)
						if i == 0 {
							top = 4
						}
						ui.Text(g.Title).Style(s.FontSize(d.Type.Footnote), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted),
							s.Padding(top, 8, 4)).Role(ui.RoleHeading)
					}
					if len(g.Items) == 0 && g.Empty != "" {
						Footnote(g.Empty).Style(s.Padding(6, 8))
					}
					for _, it := range g.Items {
						item(it)
					}
				}
			})
		})
	})
}
