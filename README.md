# mygo-kit

Components for [MyGo](https://github.com/egoist/mygo)'s native UI, with
designs for **macOS** and **iOS / iPadOS**. Windows and Android have
preliminary designs that can be previewed in the gallery.

## Use

```sh
go get github.com/zucchiniEvader/mygo-kit
```

```go
import kit "github.com/zucchiniEvader/mygo-kit"

nav := kit.NewNavigation("Notes", selected, groups, content) // once, in the app's state

func view() {
	kit.Setup() // theme, material, tooltips and notices of the window
	nav.View()  // split view on Mac and iPad, UIKit's stack on iPhone
}

func content(id string) {
	kit.Form(func() {
		kit.Section("Sync", func() {
			kit.Row("iCloud", func() { kit.Toggle(app.sync, "iCloud") })
		})
	})
}
```

On macOS give the window `TitleBarStyle: mygo.TitleBarHiddenInset` and
`Vibrancy: mygo.VibrancySidebar`, as `examples/gallery/main.go` does.

## Components

| | |
|---|---|
| Window | `Navigation` (sidebar with a search, toolbar, inspector), `SettingsWindow` (as high as its pane, with the app's menu), `Settings`, `ToolGroup`, `OnGlass` (Liquid Glass for what floats over content) |
| Buttons | `Button`, `ButtonWith`, `IconButton`, `SmallIconButton`, `RoundButton`, `MenuButton`, `MenuButtonWith`, `WithMenu` (a menu for any element, drawn as UIKit's on iOS), `Picker`, `AppearancePicker`, `LanguagePicker`, `PathField` (a file or a folder), `Segments` |
| Input | `TextField`, `SecureField`, `SearchField`, `TextArea`, `Stepper`, `Slider`, `Toggle`, `Checkbox`, `Radios`, `Choices` and `CheckRow` (options that are rows), `Composer` (the field of a chat) |
| Lists | `SourceList` (its `Group`s can be folders that collapse, with buttons and a menu, and its `Item`s have menus), `Matching` (the items a search finds), `SidebarButton`, `List`, `Table`, `Tree` |
| Overlays | `Sheet`, `Confirm`, `SheetFor` and `ConfirmFor` (about the item a signal holds), `Popover`, `Notify` |
| Content | `Form`, `Page`, `Frame`, `Chat` (rows that follow their end, under a `Composer`), `Questions` (one at a time, answered together), `Section`, `Row`, `ValueRow`, `CustomRow`, `Card`, `Badge`, `Progress`, `Spinner`, `Empty`, `Banner`, `Divider`, `Disclosure`, `CodeBox`, `Diff` (what changed in a file), `Dot`, `Icon`, text styles |

`Form` and `Page` scroll what they hold. A `List`, `Table` or `Tree` scrolls
itself: put it in a `Frame`.

A `Navigation` makes its content again for each item. For a window whose
content stays, as a chat with a message being typed, set `Steady`, and follow
`Selected` in the content. What scrolls there tells the toolbar:
`bar := kit.ToolbarOver()`, then `bar.Scrolls(list)`. To show one content or
another, make each in `bar.Over`.

Set `Search` for a field over the items, which `FocusSearch` gives the keys. An
app that shows only some of its items gives all of them while `Searching`.

Give each item a stable ID unique across the groups of a `SourceList`.
It builds the visible rows and a small buffer around them. Keep persistent
row state in the app, since a row can leave the view. When deleting the
selected item, set `Selected` to the replacement ID or to `""` to return
to the root. A search can hide an item without clearing the selection.

In every list the chosen row shows in the accent only while the keyboard moves
the choice; chosen with the pointer it is gray, with or without the focus.

## Accessibility and materials

`Setup` follows system text scaling. Let labels wrap and use minimum heights
for controls in custom rows. At large sizes, the kit stacks labels and
controls, lays out segments vertically and opens a default phone sheet
near full height. Explicit `SheetOptions.Detents` still apply.

On supported Apple systems the kit observes Show Borders. A design can
also request outlines with `ShowBorders`. The Mac sidebar uses native
glass in a compatible vibrant window. Glass over elements drawn by MyGo
uses the scene renderer, which follows reduced transparency and high
contrast. Set `Design.GlassTint` to a function reading an app color signal
for these surfaces. MyGo does not expose the system glass tint slider
as a numeric preference.

## Languages

What the kit says itself, as "Done" or "Hide Sidebar", is in the language the
app shows, in English, Simplified and Traditional Chinese and Japanese so far.
The languages are those of the app's own
[catalogs](https://github.com/egoist/mygo/blob/main/docs/i18n.md), which can
change a message of the kit or bring another language, with the keys of
[`locales/en.json`](locales/en.json):

```json
{ "kit.done": "Fertig", "kit.hideSidebar": "Seitenleiste ausblenden" }
```

## Another platform

A platform is a `Design`: themes, colors, measures, type sizes, and `Parts`,
functions that replace a component whose shape differs. Components never ask
which system they run on.

```go
d := *kit.Lookup("windows")
d.Metrics.Control = 32
d.Parts.Toggle = func(on *ui.Signal[bool], label string) ui.Element { … }
kit.Register(&d)
```

`StackBelow` sets the width at which navigation changes independently of
`Touch`. A negative value keeps the split view. Zero uses a 600 pt breakpoint
on touch designs and a split view on desktop. `SolidSurfaces` disables glass.
Use `Parts.Navigation`, `Parts.Menu` and `Parts.Surface` to supply a platform's
navigation, menus and floating surfaces.

Icons use SF Symbol names. Register the app's SVGs with `RegisterIcon`
and check coverage with `HasIconFallback`. Windows and Android use
`SVGOnly` even when previewed on an Apple host. See
[the gallery icons](examples/gallery/gallery/icons.go).

## Gallery

```sh
go run ./examples/gallery
KIT_DESIGN=ios go run ./examples/gallery      # iOS's look in a Mac window
go tool mygo dev -platform ios examples/gallery
KIT_SHOTS=/some/folder go test -count=1 ./examples/gallery/gallery   # every page as a picture
```

## Checks and benchmarks

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=1 ./...
go test -p 1 -run '^$' -bench . -benchmem -benchtime=400ms -count=5 . ./examples/gallery/gallery
```

Compare medians on the same host. `BenchmarkSearch` changes the query to
match half the items. The `SourceList` timing includes filtering and a frame.
The gallery benchmark includes opening and closing a test window. MyGo's
Tester measures CPU work through scene construction. Measure frame times,
GPU work and input latency separately on target devices with release builds.

## License

[MIT](LICENSE)
