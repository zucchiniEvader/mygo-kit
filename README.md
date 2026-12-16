# mygo-kit

Components for [MyGo](https://github.com/egoist/mygo)'s native UI that look
and behave as the platform's own. Complete for **macOS** and **iOS / iPadOS**;
Windows and Android run on the same components with starting measures and
colors of their own, and can be taken further without changing a component.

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
| Content | `Form`, `Page`, `Frame`, `Chat` (rows that follow their end, under a `Composer`), `Questions` (one at a time, answered together), `Section`, `Row`, `ValueRow`, `CustomRow`, `Card`, `Badge`, `Progress`, `Spinner`, `Empty`, `Banner`, `Divider`, `Disclosure`, `CodeBox`, `Dot`, `Icon`, text styles |

`Form` and `Page` scroll what they hold. A `List`, `Table` or `Tree` scrolls
itself: put it in a `Frame`.

A `Navigation` makes its content again for each item. For a window whose
content stays, as a chat with a message being typed, set `Steady`, and follow
`Selected` in the content. What scrolls there tells the toolbar:
`bar := kit.ToolbarOver()`, then `bar.Scrolls(list)`.

Set `Search` for a field over the items, which `FocusSearch` gives the keys. An
app that shows only some of its items gives all of them while `Searching`.

In every list the chosen row shows in the accent only while the keyboard moves
the choice; chosen with the pointer it is gray, with or without the focus.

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

Icons are SF Symbols by name. Other systems have none: give `RegisterIcon` an
SVG for each name the app uses (the kit brings those it uses itself).

## Gallery

```sh
go run ./examples/gallery
KIT_DESIGN=ios go run ./examples/gallery      # iOS's look in a Mac window
go tool mygo dev -platform ios examples/gallery
KIT_SHOTS=/some/folder go test ./examples/gallery/gallery   # every page as a picture
```

## License

[MIT](LICENSE)
