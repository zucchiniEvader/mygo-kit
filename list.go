package kit

import (
	"slices"
	"strings"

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
	// Menu fills the row's context menu. On a phone the row has a button for
	// it.
	Menu func(m *ui.Menu)
}

// SidebarButton is a row of a sidebar that does something, in a
// Navigation's SidebarTop. It shows as chosen while selected holds, for
// what has no item of its own; nil is never.
func SidebarButton(icon, label string, selected func() bool, onClick func()) ui.Element {
	d := Current()
	side := d.Metrics.SidebarRow * 0.28
	return ui.ButtonBase().Label(label).OnClick(onClick).Style(
		s.Width(s.Fill), s.Height(d.Metrics.SidebarRow), s.Padding(0, side), s.Gap(side), s.Align(s.Center), s.Justify(s.Start), s.Radius(d.Metrics.RowRadius),
		s.Background(func() s.Color {
			if selected != nil && selected() {
				return d.Colors.Selected
			}
			return s.Transparent
		}),
		s.Hover(s.Background(d.Colors.FillHover)), s.Pressed(s.Background(d.Colors.FillPressed)),
	).Children(func() {
		Icon(icon, d.Metrics.Icon+1, s.Palette.Accent)
		ui.Text(label).Style(s.SingleLine(true), s.MinWidth(0))
	})
}

// Group is items under a title, which may be empty.
type Group struct {
	Title string
	Items []Item
	// Empty is what to say where there are no items.
	Empty string
	// Icon is an SF Symbol. With one the title is a row as its items are,
	// which go in under it: a folder and what is in it.
	Icon string
	// Tooltip says more about the title, as a folder's whole path.
	Tooltip string
	// Collapsed, where set, has a click on the title hide and show the items,
	// and Left and Right those around the chosen one. Phones show all.
	Collapsed *ui.Signal[bool]
	// Actions makes small buttons at the title's end, which show while the
	// pointer is over it or one has the focus. On a phone they are a row
	// under the items.
	Actions func()
	// Menu fills the title's context menu.
	Menu func(m *ui.Menu)
	// Footer makes what comes after the items, as a button for more of them.
	// It hides with them.
	Footer func()
}

// Matching returns the groups with only the items a search finds: those in
// whose Label, or the title of their group, every word of query is. They
// show even where their group is collapsed. Without a word it returns the
// groups as they are, and where nothing matches one that says so.
func Matching(groups []Group, query string) []Group {
	words := strings.Fields(strings.ToLower(query))
	if len(words) == 0 {
		return groups
	}
	var out []Group
	for _, g := range groups {
		var found []Item
		for _, it := range g.Items {
			in := strings.ToLower(g.Title + "\n" + it.Label)
			if !slices.ContainsFunc(words, func(w string) bool { return !strings.Contains(in, w) }) {
				found = append(found, it)
			}
		}
		if len(found) > 0 {
			g.Items, g.Collapsed, g.Footer = found, nil, nil
			out = append(out, g)
		}
	}
	if len(out) == 0 {
		return []Group{{Empty: say("noResults")}}
	}
	return out
}

func (g Group) hidden() bool { return g.Collapsed != nil && g.Collapsed.Get() }

// SourceList chooses what the rest of the window shows, as Finder's
// sidebar. It is one stop of Tab.
func SourceList(label string, selected *ui.Signal[string], groups func() []Group) ui.Element {
	list, _ := sourceList(label, selected, groups, nil)
	return list
}

// sourceList returns the list and what its keys do, for a field that gives
// it some of its own.
func sourceList(label string, selected *ui.Signal[string], groups func() []Group, onOpen func(id string)) (ui.Element, func(ui.KeyEvent) bool) {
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
	keys := func(k ui.KeyEvent) bool {
		if k.Mods != 0 {
			return false
		}
		// at is the chosen one among the rows there are, or the next one after
		// it where its group hides it.
		var ids []string
		var around *ui.Signal[bool]
		at, gone := -1, false
		for _, g := range ui.Untrack(groups) {
			hidden := g.Collapsed != nil && g.Collapsed.Peek()
			for _, it := range g.Items {
				if it.ID == selected.Peek() {
					at, gone, around = len(ids), hidden, g.Collapsed
				}
				if !hidden {
					ids = append(ids, it.ID)
				}
			}
		}
		to := at
		switch k.Key {
		case ui.KeyLeft, ui.KeyRight:
			if around == nil {
				return false
			}
			around.Set(k.Key == ui.KeyLeft)
			return true
		case ui.KeyDown:
			if !gone {
				to++
			}
		case ui.KeyUp:
			to--
		case ui.KeyHome:
			to = 0
		case ui.KeyEnd:
			to = len(ids) - 1
		case ui.KeyEnter:
			if gone {
				return false
			}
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
	}
	list.OnKey(keys)

	side := m.SidebarRow * 0.28
	item := func(it Item, indent float32) {
		chosen := func() bool { return selected.Get() == it.ID }
		lit := func() bool { return chosen() && c.accent() }
		row := ui.Row().Role(ui.RoleOption).Label(it.Label).AccessSelected(chosen).Style(
			s.Width(s.Fill), s.Align(s.Center), s.Gap(side), s.MinHeight(m.SidebarRow), s.Padding(0, side, 0, side+indent),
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
		if it.Menu != nil {
			withContextMenu(row, it.Menu)
		}
		rows[it.ID] = row
	}

	// title is a group's, which returns how far its items go in.
	title := func(g Group, first bool) float32 {
		if g.Title == "" {
			return 0
		}
		top, glyph, indent := float32(12), m.Icon+1, float32(0)
		if first {
			top = 4
		}
		look := s.Of(s.FontSize(d.Type.Footnote), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
		row := ui.Row().Group().Label(g.Title).Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(side), s.NoShrink(true), s.Padding(0, side))
		if g.Icon != "" {
			look, indent = s.FontWeight(s.Medium), glyph+side
			row.Style(s.MinHeight(m.SidebarRow), s.Radius(m.RowRadius))
			if !first {
				row.Style(s.Margin(6, 0, 0, 0))
			}
		} else {
			row.Style(s.Padding(top, side, 4, side))
		}
		row.Role(ui.RoleHeading)
		if g.Collapsed != nil {
			row.Role(ui.RoleDisclosure).Expanded(func() bool { return !g.Collapsed.Get() }).
				OnClick(func() { g.Collapsed.Set(!g.Collapsed.Peek()) })
		}
		if g.Menu != nil {
			withContextMenu(row, g.Menu)
		}
		if g.Tooltip != "" {
			row.Tooltip(g.Tooltip)
		}
		// later shows with the pointer over the title.
		later := s.Of(s.Opacity(0), s.GroupHover(s.Opacity(1)), s.FocusWithin(s.Opacity(1)))
		row.Children(func() {
			if g.Icon != "" {
				Icon(g.Icon, glyph, s.Palette.TextMuted)
			}
			ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(5)).Children(func() {
				ui.Text(g.Title).Style(look, s.MinWidth(0), s.SingleLine(true))
				if g.Collapsed == nil {
					return
				}
				// Which way it goes is plain from the items; that they are hidden is not.
				ui.Show(g.Collapsed, func() {
					Icon("chevron.right", m.Icon*0.55, s.Palette.TextMuted, Bold)
				}, func() {
					Icon("chevron.down", m.Icon*0.55, s.Palette.TextMuted, Bold).Style(later)
				})
			})
			if g.Actions != nil {
				// They take no room from the title until then.
				ui.Row().Style(s.Align(s.Center), s.NoShrink(true), s.Margin(0, -side*0.5, 0, 0), later, s.MaxWidth(0), s.Overflow(s.Clip),
					s.GroupHover(s.Opacity(1), s.MaxWidth(200)), s.FocusWithin(s.Opacity(1), s.MaxWidth(200))).Children(g.Actions)
			}
		})
		return indent
	}

	list.Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(2, 10, 10), s.Gap(1)).Children(func() {
			ui.Dynamic(func() {
				clear(rows)
				for i, g := range groups() {
					indent := title(g, i == 0)
					ui.Show(func() bool { return !g.hidden() }, func() {
						ui.Column().Style(s.Width(s.Fill), s.Gap(1), s.NoShrink(true)).Children(func() {
							if len(g.Items) == 0 && g.Empty != "" {
								Footnote(g.Empty).Style(s.Padding(6, side, 6, side+indent))
							}
							for _, it := range g.Items {
								item(it, indent)
							}
							if g.Footer != nil {
								ui.Row().Style(s.Width(s.Fill), s.Padding(0, side, 0, indent), s.NoShrink(true)).Children(g.Footer)
							}
						})
					}, nil)
				}
			})
		})
	})
	return list, keys
}
