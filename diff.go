package kit

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// diffLines is how many lines a Diff shows, as nobody reads a longer one here.
const diffLines = 1500

// Diff shows what changed in a file, in color: lines as git diff prints
// them, beginning with "+", "-" or " ", with "@@" over each part. What git
// says of the file before the first part is left out. It grows to 360 DIPs
// and scrolls from there; give it another MaxHeight for more.
func Diff(label, text string) ui.Element {
	d := Current()
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	if strings.HasPrefix(text, "diff ") {
		for i, l := range lines {
			if strings.HasPrefix(l, "@@") {
				lines = lines[i:]
				break
			}
		}
	}
	more := len(lines) - diffLines
	if more > 0 {
		lines = lines[:diffLines]
	}
	side := s.Padding(1, 10)
	return ui.ScrollView().Label(label).Style(s.Width(s.Fill), s.MaxHeight(360), s.Radius(8), s.Background(d.Colors.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(8, 0)).Children(func() {
			for i, l := range lines {
				el := Code(l).Selectable().Style(s.Width(s.Fill), side)
				switch {
				case strings.HasPrefix(l, "+"):
					el.Style(s.Background(s.Palette.Success.Alpha(0.16)))
				case strings.HasPrefix(l, "-"):
					el.Style(s.Background(s.Palette.Danger.Alpha(0.14)))
				case strings.HasPrefix(l, "@@"):
					el.Style(s.TextColor(s.Palette.TextMuted))
					if i > 0 {
						el.Style(s.Margin(6, 0, 0, 0))
					}
				}
			}
			if more > 0 {
				Footnote(sayWith("moreLines", "count", more)).Style(s.Padding(6, 10, 0, 10))
			}
		})
	})
}
