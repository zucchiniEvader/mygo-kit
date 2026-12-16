package kit

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestQuestions(t *testing.T) {
	each(t, func(t *testing.T) {
		q := NewQuestions(
			Question{ID: "color", Text: "Which color?", Required: true, Choices: []Choice[string]{{Value: "r", Label: "Red"}, {Value: "b", Label: "Blue", Note: "Recommended"}}},
			Question{ID: "parts", Text: "Which parts?", Note: "All are painted.", Several: true, Choices: []Choice[string]{{Value: "d", Label: "Doors"}, {Value: "w", Label: "Walls"}}},
			Question{ID: "more", Text: "Anything else?", Words: true},
		)
		var got []Answer
		skipped, shown := 0, ui.NewSignal(true)
		q.OnAnswer, q.OnSkip = func(a []Answer) { got = a }, func() { skipped++ }
		tt := show(t, 400, 500, func() { ui.Show(shown, func() { q.View() }, nil) })
		tt.Frame()
		says := func(texts ...string) {
			t.Helper()
			tt.Frame()
			for _, v := range texts {
				if !tt.HasText(v) {
					t.Errorf("%q is not in %q", v, tt.Texts())
				}
			}
		}
		press := func(label string) { t.Helper(); click(t, tt, label); tt.Frame() }

		says("1 of 3", "Which color?", "Recommended")
		q.next() // not without an answer
		says("Which color?")
		press("Blue")
		press("Next")
		says("2 of 3", "All are painted.", "Choose any number.")
		press("Doors")
		press("Walls")

		// The answers stay as the view is made anew.
		shown.Set(false)
		tt.Frame()
		shown.Set(true)
		says("2 of 3")
		press("Back")
		if !tt.Checked("Blue") {
			t.Error("the first answer is gone")
		}
		press("Next")
		press("Next")
		says("3 of 3", "Send Answer")
		if err := tt.Focus("Answer"); err != nil {
			t.Fatal(err)
		}
		tt.Type("  No  ")
		tt.Key(0, ui.KeyEnter)
		if s := fmt.Sprint(got); s != "[{color [b] } {parts [d w] } {more [] No}]" {
			t.Errorf("answered %s", s)
		}
		press("Skip All")
		if skipped != 1 {
			t.Errorf("skipped %d times", skipped)
		}
		if u := tt.Untracked(); len(u) > 0 {
			t.Errorf("untracked reads: %v", u)
		}
	})
}

// What was not answered is left out, and nothing at all is no answer.
func TestQuestionsLeftOut(t *testing.T) {
	q := NewQuestions(Question{ID: "a", Text: "A?", Words: true}, Question{ID: "b", Text: "B?", Words: true, Lines: true})
	var got []Answer
	q.OnAnswer = func(a []Answer) { got = a }
	q.next()
	q.next()
	if got != nil || !q.last() {
		t.Fatalf("answered %v with nothing", got)
	}
	q.list[1].words.Set("yes")
	q.next()
	if s := fmt.Sprint(got); s != "[{b [] yes}]" {
		t.Errorf("answered %s", s)
	}
	NewQuestions().next() // none
}
