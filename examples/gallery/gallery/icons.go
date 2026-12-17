package gallery

import kit "github.com/zucchiniEvader/mygo-kit"

// The gallery also runs without SF Symbols. Keep application artwork here,
// separate from the symbols needed by the kit itself.
func init() {
	const folder = "M2 4h4l2 2h6v7H2z"
	for name, path := range map[string]string{
		"arrow.right.circle":           "M14 8a6 6 0 1 1-12 0 6 6 0 0 1 12 0M5 8h6M8 5l3 3-3 3",
		"gearshape":                    "M13 8a5 5 0 1 1-10 0 5 5 0 0 1 10 0M10 8a2 2 0 1 1-4 0 2 2 0 0 1 4 0M8 1v2m0 10v2M1 8h2m10 0h2M3 3l1.5 1.5m7 7L13 13M3 13l1.5-1.5m7-7L13 3",
		"network":                      "M14 8a6 6 0 1 1-12 0 6 6 0 0 1 12 0M2 8h12M8 2q-5 6 0 12 5-6 0-12",
		"button.programmable":          "M5 4h6a4 4 0 0 1 0 8H5a4 4 0 0 1 0-8M5 8h6",
		"character.cursor.ibeam":       "M1 12l3-8 3 8M2 10h4M9 3h5m-5 10h5M11.5 3v10",
		"switch.2":                     "M4 2h8a2.5 2.5 0 0 1 0 5H4a2.5 2.5 0 0 1 0-5M4 4.5h.6M4 9h8a2.5 2.5 0 0 1 0 5H4a2.5 2.5 0 0 1 0-5M12 11.5h-.6",
		"bubble.left.and.bubble.right": "M2 2h9v7H6l-3 2V9H2zM13 6h1v6h-1v2l-3-2H7",
		"questionmark.bubble":          "M2 2h12v10H8l-4 2v-2H2zM6.5 5a1.6 1.6 0 1 1 2 2L8 8M8 10v.1",
		"tablecells":                   "M2 3h12v10H2zM2 6h12M2 9.5h12M6 6v7m4-7v7",
		"folder":                       folder, "folder.fill": folder + "M4 8h8M4 10h8",
		"doc.text":               "M3 2h7l3 3v9H3zM10 2v3h3M6 8h4m-4 3h4",
		"chart.bar":              "M2 2v12h12M5 11V8m4 3V4m4 7V6",
		"rectangle.on.rectangle": "M2 2h9v3M2 2v9h3M5 5h9v9H5z",
		"circle.lefthalf.filled": "M14 8a6 6 0 1 1-12 0 6 6 0 0 1 12 0M8 2v12M6 3v10M4 5v6",
		"trash":                  "M2 4h12M6 4V2h4v2M4 4l1 10h6l1-10M7 7v4m2-4v4",
		"square.and.arrow.up":    "M5 7H3v7h10V7h-2M8 10V1M5 4l3-3 3 3",
		"heart":                  "M8 14 2.5 8C-1 3 5 0 8 5c3-5 9-2 5.5 3z",
		"bold":                   "M5 3h4a2.5 2.5 0 0 1 0 5H5h5a2.5 2.5 0 0 1 0 5H5zM6 3v10",
		"italic":                 "M7 3h6M3 13h6M10 3 6 13",
		"underline":              "M4 2v5a4 4 0 0 0 8 0V2M3 14h10",
		"wifi":                   "M1 5q7-6 14 0M3.5 8q4.5-4 9 0M6 11q2-2 4 0M8 13v.1",
		"icloud":                 "M5 12a3 3 0 0 1-1-6 4.5 4.5 0 0 1 8 1 2.5 2.5 0 0 1 0 5z",
	} {
		if err := kit.RegisterIcon(name, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"><path d="`+path+`"/></svg>`); err != nil {
			panic(err)
		}
	}
}
