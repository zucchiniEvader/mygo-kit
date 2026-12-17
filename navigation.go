package kit

import (
	"net/url"
	"strings"

	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Navigation is the frame of a window: a sidebar choosing what the rest
// shows. Where there is room it is a split view, with a toolbar over the
// content and an inspector at its end; on a phone, the sidebar is a list
// whose rows go to a page, on the system's own stack of screens. Make it
// once, in the app's state, and call View in the window's view.
type Navigation struct {
	// Title heads the list on a phone, and names the sidebar.
	Title string
	// Selected is the ID of the item chosen.
	Selected *ui.Signal[string]
	// Groups are the sidebar's items. It is tracked.
	Groups func() []Group
	// Content makes what an item shows, usually a Form or a Page.
	Content func(id string)
	// PageTitle names what an item shows, its Label by default.
	PageTitle func(id string) string
	// Subtitle goes under the title in a toolbar.
	Subtitle func(id string) string
	// Tools make an item's buttons: at the end of the toolbar, or in a bar
	// at the bottom of a phone. Each makes a group on a glass of its own.
	Tools []func(id string)
	// HiddenTools makes buttons beside Show Sidebar, for what the sidebar
	// offers while it shows.
	HiddenTools func()
	// OnOpen runs when the user chose an item, which Selected then names:
	// pressed it, the chosen one too, or went to it with the keys.
	OnOpen func(id string)
	// Steady has a split view make Content and Tools once, which then follow
	// Selected themselves, for a content that keeps its focus and what is
	// typed as another item is chosen.
	Steady bool
	// Search, where set, is what a field over the items looks for: they are
	// then those Matching finds. Groups gives all there are while Searching.
	Search *ui.Signal[string]
	// SidebarTop and SidebarBottom stay in place over and under the items.
	SidebarTop, SidebarBottom func()
	// Inspector makes the panel about what is chosen, which Tools or a menu
	// show by InspectorShown. Phones have none: use a Sheet.
	Inspector      func(id string)
	InspectorShown *ui.Signal[bool]

	SidebarHidden                *ui.Signal[bool]
	SidebarWidth, InspectorWidth *ui.Signal[float32]

	router      *ui.Router
	stackWindow *ui.Context
	search      *ui.TextInputElement
	labels      []searchLabel
}

// NewNavigation returns a Navigation that shows the item selected names.
func NewNavigation(title string, selected *ui.Signal[string], groups func() []Group, content func(id string)) *Navigation {
	return &Navigation{
		Title: title, Selected: selected, Groups: groups, Content: content,
		InspectorShown: ui.NewSignal(false), SidebarHidden: ui.NewSignal(false),
		SidebarWidth: ui.NewSignal[float32](230), InspectorWidth: ui.NewSignal[float32](260),
		router: ui.NewRouter("/"),
	}
}

// ToggleSidebar shows or hides the sidebar.
func (n *Navigation) ToggleSidebar() { n.SidebarHidden.Set(!n.SidebarHidden.Peek()) }

// Searching reports, tracked, whether the items are those of a search.
func (n *Navigation) Searching() bool {
	return n.Search != nil && strings.TrimSpace(n.Search.Get()) != ""
}

// FocusSearch has the field of Search take the keys, as ⌘F does, and shows
// the sidebar for it.
func (n *Navigation) FocusSearch() {
	n.SidebarHidden.Set(false)
	if n.Search == nil {
		return
	}
	if n.stackWindow != nil && n.router.CanGoBack() {
		// Wait for the root page to own the field again before focusing.
		n.router.Back()
		n.stackWindow.Post(n.focusField)
		return
	}
	n.focusField()
}

func (n *Navigation) focusField() {
	if n.search != nil && n.search.Valid() {
		n.search.Focus()
		n.search.SetTextSelection(0, len([]rune(n.Search.Peek())))
	}
}

// groups are those the sidebar shows, tracked.
func (n *Navigation) groups() []Group {
	if n.Search == nil {
		return n.Groups()
	}
	return matching(n.Groups(), n.Search.Get(), &n.labels)
}

// Open shows an item, on a phone as a page over the list.
func (n *Navigation) Open(id string) {
	n.Selected.Set(id)
	n.showItem(id)
}

func (n *Navigation) showItem(id string) {
	if id == "" {
		n.router.Back()
		return
	}
	if n.router.Path() != "/" {
		n.router.Replace(itemPath(id))
	} else {
		n.router.Push(itemPath(id))
	}
}

func itemPath(id string) string { return "/item/" + url.PathEscape(id) }

func (n *Navigation) title(id string) string {
	if n.PageTitle != nil {
		return n.PageTitle(id)
	}
	for _, g := range n.Groups() {
		for _, it := range g.Items {
			if it.ID == id {
				return it.Label
			}
		}
	}
	return n.Title
}

// View makes the navigation, which fills the window.
func (n *Navigation) View() {
	d := Current()
	if d.Parts.Navigation != nil {
		d.Parts.Navigation(n)
		return
	}
	limit := d.stackWidth()
	if limit <= 0 {
		n.split()
		return
	}
	// A phone's window has no size until it is on the system's stack of
	// screens, and a router showing its pages there before that shows no
	// navigation bar: MyGo tells UIKit of the pages once, and UIKit has
	// nowhere to put them yet.
	// Returning to the list keeps Selected. Preserve that root until the
	// user chooses again, even if the window crosses the breakpoint.
	size := ui.Current().Size()
	initial := true
	ui.Watch(n.Selected.Get, func(id, _ string) {
		if n.router.Path() != "/" || !initial && size.Get().Width >= limit {
			n.showItem(id)
		}
		initial = false
	})
	ui.DynamicOn(func() [2]bool { w := size.Get().Width; return [2]bool{w > 0, w < limit} }, func(now [2]bool) {
		switch {
		case !now[0]:
		case now[1]:
			n.stack()
		default:
			n.split()
		}
	})
}

func (d *Design) stackWidth() float32 {
	if d.StackBelow == 0 && d.Touch {
		return 600
	}
	return d.StackBelow
}

var fill = s.Of(s.Width(s.Fill), s.Height(s.Fill))

func (n *Navigation) split() {
	ui.Split(n.SidebarWidth, n.sidebar, func() {
		if n.Inspector == nil {
			n.main()
			return
		}
		ui.Split(n.InspectorWidth, n.main, n.inspector).Second().Reset(260).
			Limits(ui.SplitLimits{FirstMin: 320, SecondMin: 220, SecondMax: 400}).
			Collapsed(func() bool { return !n.InspectorShown.Get() }).Style(fill)
	}).Reset(230).Limits(ui.SplitLimits{FirstMin: 190, FirstMax: 400, SecondMin: 360}).
		Collapsed(n.SidebarHidden).Style(fill)
}

// glassEdge is how far the glass of a pane goes past it on each side.
const glassEdge = 32

// pane is a side panel's face: the window's material, or a color where it
// has none.
func pane() ui.Element {
	d, c := Current(), ui.Current()
	vibrant := c.Vibrancy()
	transparent := func() bool { return !d.SolidSurfaces && vibrant.Get() && !c.Preferences().ReduceTransparency }
	el := ui.Column().Style(fill, s.Background(func() s.Color {
		if transparent() {
			return s.Transparent
		}
		if d.Touch {
			return d.Colors.Grouped
		}
		return s.Palette.Surface
	}))
	// Native glass samples below the window surface. It belongs in a
	// transparent pane, never over text painted in the same scene.
	// AppKit lights and outlines its edges. They reach past the pane, under
	// the content and out of the window, or they would darken the divider.
	if c.NativeGlassSupported() && !d.SolidSurfaces {
		el.Children(func() {
			ui.Show(transparent, func() {
				ui.Box().Style(s.Position(s.Absolute), s.Left(-glassEdge), s.Top(-glassEdge), s.Right(-glassEdge), s.Bottom(-glassEdge)).
					PassThrough(true).AccessHidden(true).NativeGlass(ui.NativeGlassSpec{})
			})
		})
	}
	return el
}

func (n *Navigation) sidebar() {
	m := Current().Metrics
	pane().Children(func() {
		// On macOS the traffic lights sit over the start of this row.
		ui.Row().DragWindow().Style(s.Width(s.Fill), s.Height(m.Toolbar), s.Padding(0, 12), s.Align(s.Center), s.Justify(s.End), s.NoShrink(true)).Children(func() {
			IconButton("sidebar.leading", say("hideSidebar"), n.ToggleSidebar)
		})
		var list ui.Element
		var keys func(ui.KeyEvent) bool
		if n.Search != nil {
			ui.Column().Style(s.Width(s.Fill), s.Padding(0, 10, 10), s.NoShrink(true)).Children(func() {
				// Both open the first item, and Down goes on in the list.
				first := func() bool { return keys(ui.KeyEvent{Key: ui.KeyHome}) }
				n.search = SearchField(n.Search, say("search")).OnTextKey(func(k ui.TextKey) bool {
					if k.Key != ui.KeyDown || k.Mods != 0 {
						return false
					}
					list.Focus()
					return first()
				}).OnSubmit(func() {
					if ui.Untrack(n.Searching) {
						first()
					}
				})
			})
		}
		if n.SidebarTop != nil {
			ui.Column().Style(s.Width(s.Fill), s.Padding(0, 10, 2), s.Gap(2), s.NoShrink(true)).Children(n.SidebarTop)
		}
		list, keys = sourceList(n.Title, n.Selected, n.groups, func(id string) {
			if Current().stackWidth() > 0 {
				n.showItem(id) // also when reselecting the row after Back
			}
			if n.OnOpen != nil {
				n.OnOpen(id)
			}
		})
		if n.SidebarBottom != nil {
			ui.Column().Style(s.Width(s.Fill), s.Padding(8, 18, 12), s.NoShrink(true)).Children(n.SidebarBottom)
		}
	})
}

// main is the content of the item chosen, going under a toolbar.
func (n *Navigation) main() {
	ui.Box().Style(fill, s.Background(Current().Colors.Grouped)).Children(func() {
		if n.Steady {
			n.page(n.Selected.Get)
			return
		}
		ui.DynamicOn(n.Selected.Get, func(id string) { n.page(func() string { return id }) })
	})
}

// page makes the content and the toolbar of the item id names.
func (n *Navigation) page(id func() string) {
	d := Current()
	outer, bar := over, Toolbar{Height: d.Metrics.Toolbar, under: ui.NewSignal(false)}
	over = bar
	ui.Column().Style(fill).Children(func() { n.Content(ui.Untrack(id)) })
	over = outer

	top := s.Of(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Height(bar.Height))
	ui.Show(bar.under, func() {
		edge := ui.Box().Style(top)
		if d.SolidSurfaces {
			edge.Style(s.Background(d.Colors.Grouped))
		} else {
			edge.Material(glass.ScrollEdge{Hard: true})
		}
	}, nil)
	title := ui.Current().TitleBar()
	ui.Row().DragWindow().Style(top, s.Align(s.Center), s.Gap(10), s.Padding(func() s.Edges {
		left := d.Metrics.Margin
		if n.SidebarHidden.Get() {
			left = title.Get().Left + 12 // after the traffic lights
		}
		return s.Pad(0, title.Get().Right+12, 0, left)
	})).Children(func() {
		ui.Show(n.SidebarHidden, func() {
			ui.Row().Style(s.Gap(2), s.NoShrink(true)).Children(func() {
				IconButton("sidebar.leading", say("showSidebar"), n.ToggleSidebar)
				if n.HiddenTools != nil {
					n.HiddenTools()
				}
			})
		}, nil)
		ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text(func() string { return n.title(id()) }).Style(barFont(d.Type.Headline), s.FontWeight(s.Bold), s.SingleLine(true)).Role(ui.RoleHeading)
			if n.Subtitle != nil {
				ui.Show(func() bool { return n.Subtitle(id()) != "" }, func() {
					Footnote(func() string { return n.Subtitle(id()) }).Style(barFont(d.Type.Footnote), s.SingleLine(true))
				})
			}
		})
		n.tools(ui.Untrack(id))
	})
}

func (n *Navigation) tools(id string) {
	for _, group := range n.Tools {
		ToolGroup(func() { group(id) })
	}
}

func (n *Navigation) inspector() {
	d := Current()
	pane().Children(func() {
		ui.Row().DragWindow().Style(s.Width(s.Fill), s.Height(d.Metrics.Toolbar), s.Padding(0, 12), s.Align(s.Center), s.Justify(s.End), s.NoShrink(true)).Children(func() {
			IconButton("sidebar.trailing", say("hideInspector"), func() { n.InspectorShown.Set(false) })
		})
		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(0, 14, 14), s.Gap(16)).Children(func() {
				ui.DynamicOn(n.Selected.Get, func(id string) { n.Inspector(id) })
			})
		})
	})
}

// toolsUp is how far a phone's tools are from the bottom.
const toolsUp = 16

// stack is the navigation of a phone.
func (n *Navigation) stack() {
	d := Current()
	n.stackWindow = ui.Current()
	ui.OnCleanup(func() { n.stackWindow = nil })
	n.router.SystemStack = true
	ui.Column().Style(fill, s.Background(d.Colors.Grouped)).Children(func() {
		n.router.View(func(r *ui.Route) {
			system := n.router.InSystemStack()
			switch {
			case r.Match("/item/{id}"):
				id := r.Param("id")
				r.Title(func() string { return n.title(id) })
				ui.Column().Style(fill, s.Background(d.Colors.Grouped)).Children(func() {
					outer := over
					over = Toolbar{}
					if len(n.Tools) > 0 {
						over.Below = toolsUp + d.Metrics.IconButton + 8
					}
					if !system {
						n.backBar(id)
					}
					n.Content(id)
					over = outer
					if len(n.Tools) > 0 {
						ui.Row().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(toolsUp), s.Justify(s.Center), s.Gap(10)).Children(func() { n.tools(id) })
					}
				})
			default:
				r.Title(n.Title)
				Form(func() {
					if !system {
						LargeTitle(n.Title)
					}
					if n.Search != nil {
						n.search = SearchField(n.Search, say("search"))
					}
					if n.SidebarTop != nil {
						n.SidebarTop()
					}
					ui.Dynamic(func() {
						ui.Column().Style(s.Width(s.Fill), s.Gap(d.Metrics.Margin*1.1)).Children(func() {
							for _, g := range n.groups() {
								Section(g.Title, func() { n.rows(g) })
							}
						})
					})
					if n.SidebarBottom != nil {
						n.SidebarBottom()
					}
				})
			}
		}).Style(fill)
	})
}

func (n *Navigation) rows(g Group) {
	if len(g.Items) == 0 && g.Empty != "" {
		CustomRow(func() { Secondary(g.Empty) })
	}
	for _, it := range g.Items {
		o := RowOptions{Title: it.Label, Icon: it.Icon, Disclosure: true, OnClick: func() {
			n.Open(it.ID)
			if n.OnOpen != nil {
				n.OnOpen(it.ID)
			}
		}}
		if it.Badge != nil || it.Trailing != nil || it.Menu != nil {
			o.Trailing = func() {
				if it.Badge != nil {
					Secondary(it.Badge)
				}
				if it.Trailing != nil {
					it.Trailing()
				}
				if it.Menu != nil {
					WithMenu(SmallIconButton("ellipsis", sayWith("moreFor", "label", it.Label), nil), it.Menu)
				}
			}
		}
		RowWith(o)
	}
	for _, more := range []func(){g.Footer, g.Actions} {
		if more != nil {
			CustomRow(more)
		}
	}
}

// backBar is the bar of a page where the system draws none.
func (n *Navigation) backBar(id string) {
	d := Current()
	ui.Row().Style(s.Width(s.Fill), s.Height(d.Metrics.Toolbar), s.Align(s.Center), s.NoShrink(true),
		s.Padding(0, 8)).Children(func() {
		IconButton("chevron.left", say("back"), n.router.Back)
		ui.Text(func() string { return n.title(id) }).Style(s.Grow(1), s.TextAlign(s.Center), s.SingleLine(true), barFont(d.Type.Headline), s.FontWeight(s.Semibold)).Role(ui.RoleHeading)
		ui.Box().Style(s.Width(d.Metrics.IconButton))
	})
}

// ToolGroup holds buttons of a toolbar that go together, on glass.
func ToolGroup(fn func()) ui.Element {
	h := Current().Metrics.IconButton + 8
	return onGlass(ui.Row().Role(ui.RoleToolbar).Style(
		s.Align(s.Center), s.Gap(2), s.Height(h), s.Padding(0, 4), s.NoShrink(true),
	), h/2, true).Children(fn)
}

// OnGlass makes el a pane of Liquid Glass with corners of a radius, for
// what floats over content that scrolls under it, as the field of a chat.
// Give it no background of its own, and the content room to scroll clear
// of it.
func OnGlass(el ui.Element, radius float32) ui.Element {
	return onGlass(el, radius, false)
}

// onGlass is OnGlass, whose pane swells a little under a finger where it is
// interactive, as the system's controls do.
func onGlass(el ui.Element, radius float32, interactive bool) ui.Element {
	d := Current()
	if d.Parts.Surface != nil {
		return d.Parts.Surface(el, radius, interactive)
	}
	if d.SolidSurfaces {
		return el.Style(s.Radius(min(radius, d.Metrics.CardRadius)), s.Background(d.Colors.Raised), s.BorderWidth(1), s.BorderColor(s.Palette.Border), controlBorder())
	}
	el.Style(s.Radius(radius),
		// Glass over plain white is white: an edge and a shadow set it apart.
		s.BorderWidth(1), s.BorderColor(s.LightDark(s.RGBA(0, 0, 0, 0.08), s.Transparent)),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 6, Color: s.RGBA(0, 0, 0, 0.07)}),
		controlBorder(),
	)
	if d.GlassTint != nil {
		return el.MaterialFunc(func() ui.Material { return glass.Glass{Interactive: interactive, Tint: d.GlassTint()} })
	}
	return el.Material(glass.Glass{Interactive: interactive})
}
