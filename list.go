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
		t = ui.Table(items, key, columns, cell).Select(selected).RowLabel(label).
			Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
		ui.Watch(lineHeight(m.SidebarRow, Current().Type.Body), func(h, _ float32) { t.RowHeight(h) })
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
			Select(selected).RowLabel(label).
			Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
		ui.Watch(lineHeight(m.SidebarRow, Current().Type.Body), func(h, _ float32) { t.RowHeight(h) })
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

// rowTip has the tip of a sidebar's row go beside it, not over the next row.
var rowTip = ui.Placement{Side: ui.SideRight, Align: s.Center, Offset: 6}

// SidebarButton is a row of a sidebar that does something, in a
// Navigation's SidebarTop. It shows as chosen while selected holds, for
// what has no item of its own; nil is never.
func SidebarButton(icon, label string, selected func() bool, onClick func()) ui.Element {
	d := Current()
	side := d.Metrics.SidebarRow * 0.28
	on := func() bool { return selected != nil && selected() }
	return ui.ButtonBase().Label(label).OnClick(onClick).TooltipPlacement(rowTip).Style(
		s.Width(s.Fill), s.MinHeight(d.Metrics.SidebarRow), s.Padding(0, side), s.Gap(side), s.Align(s.Center), s.Justify(s.Start), s.Radius(d.Metrics.RowRadius),
		// Under the pointer it is lighter than a chosen one, and pressed it is
		// as the choice is about to be, so that nothing flashes by.
		s.Dynamic(func() s.Attr {
			if on() {
				return s.Background(d.Colors.Selected)
			}
			return s.Of(s.Background(s.Transparent), s.Hover(s.Background(gray(0.1))), s.Pressed(s.Background(d.Colors.Selected)))
		}),
	).Children(func() {
		Icon(icon, d.Metrics.Icon+1, s.Palette.Accent)
		ui.Text(label).Style(s.MinWidth(0))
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
	return matching(groups, query, nil)
}

// A Navigation keeps one normalized label per position while searching.
// Check the original before reusing it, as groups can move or be renamed.
type searchLabel struct{ original, lower string }

func matching(groups []Group, query string, cache *[]searchLabel) []Group {
	words := strings.Fields(strings.ToLower(query))
	if len(words) == 0 {
		if cache != nil {
			*cache = nil
		}
		return groups
	}
	var labels []searchLabel
	if cache != nil {
		n := 0
		for _, g := range groups {
			n += len(g.Items)
		}
		if n < len(*cache) {
			clear((*cache)[n:])
		}
		*cache = slices.Grow(*cache, max(0, n-len(*cache)))[:n]
		labels = *cache
	}
	var out []Group
	var missing []string
	for _, g := range groups {
		// A word in the title matches every item. Only look up the rest
		// in each label, without joining or folding the title per row.
		title := strings.ToLower(g.Title)
		missing = missing[:0]
		for _, word := range words {
			if !strings.Contains(title, word) {
				missing = append(missing, word)
			}
		}
		var found []Item
		if len(missing) == 0 {
			found = slices.Clone(g.Items)
		} else {
			for i, it := range g.Items {
				var label string
				if labels == nil {
					label = strings.ToLower(it.Label)
				} else {
					if labels[i].original != it.Label {
						labels[i] = searchLabel{it.Label, strings.ToLower(it.Label)}
					}
					label = labels[i].lower
				}
				if !slices.ContainsFunc(missing, func(w string) bool { return !strings.Contains(label, w) }) {
					found = append(found, it)
				}
			}
		}
		if labels != nil {
			labels = labels[len(g.Items):]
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

// Item indices are nonnegative. A group may also contribute a heading,
// an empty message and a footer, none of which is a keyboard destination.
const (
	sourceTitle = -1 - iota
	sourceEmpty
	sourceFooter
)

type sourceRow struct {
	group          *Group
	section, index int
}

type sourceKey struct {
	id            string
	section, kind int
}

func (r sourceRow) key() sourceKey {
	if r.index >= 0 {
		return sourceKey{id: r.group.Items[r.index].ID}
	}
	return sourceKey{section: r.section, kind: r.index}
}

// sourceRows keeps just the positions. The virtual list makes controls,
// event handlers and bindings only for the visible rows.
func sourceRows(groups []Group) []sourceRow {
	count := 0
	for _, g := range groups {
		if g.Title != "" {
			count++
		}
		if !g.hidden() {
			count += len(g.Items) + 2
		}
	}
	out := make([]sourceRow, 0, count)
	for i, g := range groups {
		add := func(j int) { out = append(out, sourceRow{&g, i, j}) }
		if g.Title != "" {
			add(sourceTitle)
		}
		if g.hidden() {
			continue
		}
		if len(g.Items) == 0 && g.Empty != "" {
			add(sourceEmpty)
		}
		for j := range g.Items {
			add(j)
		}
		if g.Footer != nil {
			add(sourceFooter)
		}
	}
	return out
}

// sourceList returns the list and what its keys do, for a field that gives
// it some of its own.
func sourceList(label string, selected *ui.Signal[string], groups func() []Group, onOpen func(id string)) (ui.Element, func(ui.KeyEvent) bool) {
	d, c := Current(), newChoice()
	m := d.Metrics
	var rows []sourceRow
	var sections []Group
	var list *ui.ListElement[sourceRow, sourceKey]
	open := func(id string) {
		selected.Set(id)
		if onOpen != nil {
			onOpen(id)
		}
	}

	keys := func(k ui.KeyEvent) bool {
		if k.Mods != 0 {
			return false
		}
		switch k.Key {
		case ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown, ui.KeyHome, ui.KeyEnd, ui.KeyEnter:
		default:
			return false
		}
		id := selected.Peek()
		at := slices.IndexFunc(rows, func(r sourceRow) bool {
			return r.index >= 0 && r.group.Items[r.index].ID == id
		})
		var around *ui.Signal[bool]
		hidden := false
		if at >= 0 {
			around = rows[at].group.Collapsed
		} else {
			// A hidden selection sits just before the next section, even
			// when its group has no visible title.
			for section, g := range sections {
				if g.Collapsed != nil && g.Collapsed.Peek() &&
					slices.ContainsFunc(g.Items, func(it Item) bool { return it.ID == id }) {
					hidden, around = true, g.Collapsed
					at, _ = slices.BinarySearchFunc(rows, section+1, func(r sourceRow, i int) int { return r.section - i })
					break
				}
			}
		}
		to, step := at, 1
		switch k.Key {
		case ui.KeyLeft, ui.KeyRight:
			if around == nil {
				return false
			}
			around.Set(k.Key == ui.KeyLeft)
			return true
		case ui.KeyHome:
			to = 0
		case ui.KeyEnd:
			to, step = len(rows)-1, -1
		case ui.KeyUp:
			if at >= 0 {
				to, step = at-1, -1
			}
		case ui.KeyDown:
			if !hidden {
				to++
			}
		case ui.KeyEnter:
			if hidden {
				return false
			}
		}
		if at < 0 && (k.Key == ui.KeyUp || k.Key == ui.KeyEnter) {
			to = 0
		}
		for to >= 0 && to < len(rows) && rows[to].index < 0 {
			to += step
		}
		if to < 0 || to >= len(rows) {
			if at < 0 || hidden {
				return false
			}
			to = at
		}
		c.keyboard.Set(true)
		next := rows[to].group.Items[rows[to].index].ID
		list.ScrollTo(to, 0)
		if next != id {
			open(next)
		}
		return true
	}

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
				ui.Text(it.Badge).Style(fontSize(d.Type.Footnote), s.TextColor(quiet))
			}
			if it.Trailing != nil {
				it.Trailing()
			}
		})
		if it.Menu != nil {
			withContextMenu(row, it.Menu)
		}
	}

	title := func(g Group, first bool) {
		top, glyph := float32(12), m.Icon+1
		if first {
			top = 4
		}
		look := s.Of(fontSize(d.Type.Footnote), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
		row := ui.Row().Group().Label(g.Title).Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(side), s.NoShrink(true), s.Padding(0, side))
		if g.Icon != "" {
			look = s.FontWeight(s.Medium)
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
			row.Tooltip(g.Tooltip).TooltipPlacement(rowTip)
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
	}

	list = ui.List(func() []sourceRow {
		sections = groups()
		rows = sourceRows(sections)
		return rows
	}, sourceRow.key, func(r sourceRow, _ ui.ListRow) {
		g := r.group
		indent := float32(0)
		if g.Icon != "" && g.Title != "" {
			indent = m.Icon + 1 + side
		}
		switch r.index {
		case sourceTitle:
			title(*g, r.section == 0)
		case sourceEmpty:
			Footnote(g.Empty).Style(s.Padding(6, side, 6, side+indent))
		case sourceFooter:
			ui.Row().Style(s.Width(s.Fill), s.Padding(0, side, 0, indent), s.NoShrink(true)).Children(g.Footer)
		default:
			item(g.Items[r.index], indent)
		}
	}).EstimatedRowHeight(m.SidebarRow+1).RowStyle(s.Padding(0, 10, 1)).
		Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Role(ui.RoleListBox).Label(label)
	el := list.Element.Focusable().FocusRing(false)
	c.follow(el)
	el.OnKey(keys)
	return el, keys
}
