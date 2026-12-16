package kit

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Question is one of Questions. It is answered by choosing, in words, or
// both.
type Question struct {
	// ID tells its Answer from the others.
	ID   string
	Text string
	// Note explains it.
	Note string

	// Choices are the answers to choose from, one of them or any number
	// where Several is set. Their values are what the Answer has.
	Choices []Choice[string]
	Several bool

	// Words takes an answer in words, of several lines where Lines is set.
	Words, Lines bool
	// Placeholder is what shows while nothing is written, Value what is
	// written from the start.
	Placeholder, Value string

	// Required has it answered before going on.
	Required bool
}

// Answer is what was given to a Question.
type Answer struct {
	Question string
	Choices  []string
	Text     string
}

// Questions asks several things one at a time, as their choices can be
// long. It keeps the answers while its view comes and goes; show it on a
// card, as OnGlass over a Chat, or in a Sheet.
type Questions struct {
	// OnAnswer gets the answers at the end, without the questions left out.
	OnAnswer func([]Answer)
	// OnSkip has a button to answer none of them, with SkipTip as its tip.
	OnSkip  func()
	SkipTip string

	list []*question
	step *ui.Signal[int]
}

// question is a Question and what is chosen and written for it.
type question struct {
	Question
	one   *ui.Signal[string]
	many  []*ui.Signal[bool] // as Choices
	words *ui.Signal[string]
}

// NewQuestions returns Questions of which nothing is answered.
func NewQuestions(list ...Question) *Questions {
	q := &Questions{step: ui.NewSignal(0)}
	for _, v := range list {
		one := &question{Question: v, one: ui.NewSignal(""), words: ui.NewSignal(v.Value)}
		for range v.Choices {
			one.many = append(one.many, ui.NewSignal(false))
		}
		q.list = append(q.list, one)
	}
	return q
}

// answer is the one given so far, tracked.
func (v *question) answer() Answer {
	out := Answer{Question: v.ID, Text: strings.TrimSpace(v.words.Get())}
	for i, c := range v.Choices {
		if v.Several && v.many[i].Get() || !v.Several && v.one.Get() == c.Value && c.Value != "" {
			out.Choices = append(out.Choices, c.Value)
		}
	}
	return out
}

func (v *question) empty() bool {
	a := v.answer()
	return len(a.Choices) == 0 && a.Text == ""
}

// last reports, tracked, whether the question shown is the last one.
func (q *Questions) last() bool { return q.step.Get() >= len(q.list)-1 }

// stuck reports, tracked, whether there is nothing yet to go on with: an
// answer that must be given, or at the end any at all.
func (q *Questions) stuck() bool {
	missing := func(v *question) bool { return v.Required && v.empty() }
	if !q.last() {
		return missing(q.list[q.step.Get()])
	}
	return slices.ContainsFunc(q.list, missing) || !slices.ContainsFunc(q.list, func(v *question) bool { return !v.empty() })
}

// next goes on to the next question, or answers them all.
func (q *Questions) next() {
	switch {
	case ui.Untrack(q.stuck):
	case !ui.Untrack(q.last):
		q.step.Set(q.step.Peek() + 1)
	case q.OnAnswer != nil:
		var all []Answer
		for _, v := range q.list {
			if !ui.Untrack(v.empty) {
				all = append(all, ui.Untrack(v.answer))
			}
		}
		q.OnAnswer(all)
	}
}

// View shows a question, and the buttons to go through them.
func (q *Questions) View() ui.Element {
	several := len(q.list) > 1
	return ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
		if len(q.list) == 0 {
			return
		}
		ui.DynamicOn(q.step.Get, func(i int) { q.show(q.list[i]) })
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			if several {
				Footnote(func() string { return sayWith("step", "step", q.step.Get()+1, "count", len(q.list)) }).Style(s.SingleLine(true))
			}
			ui.Box().Style(s.Grow(1))
			if q.OnSkip != nil {
				word := "skip"
				if several {
					word = "skipAll"
				}
				el := Button(say(word), q.OnSkip)
				if q.SkipTip != "" {
					el.Tooltip(q.SkipTip)
				}
			}
			if several {
				Button(say("back"), func() { q.step.Set(max(q.step.Peek()-1, 0)) }).
					Disabled(func() bool { return q.step.Get() == 0 })
			}
			ButtonWith(func() string {
				if q.last() {
					return say("sendAnswer")
				}
				return say("next")
			}, ButtonOptions{Kind: Prominent}, q.next).Disabled(q.stuck)
		})
	})
}

// answersHigh is how high the choices grow before they scroll.
const answersHigh = 260

func (q *Questions) show(v *question) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.Text(v.Text).Selectable().Style(s.FontWeight(s.Medium))
		if v.Note != "" {
			Footnote(v.Note).Selectable()
		}
		if v.Several {
			Footnote(say("chooseAny"))
		}
		if len(v.Choices) > 0 {
			ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(answersHigh)).Label(say("answers")).Children(func() {
				if !v.Several {
					Choices(v.Text, v.one, v.Choices...)
					return
				}
				ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
					for i, c := range v.Choices {
						CheckRow(v.many[i], c.Label, c.Note)
					}
				})
			})
		}
		switch {
		case !v.Words:
		case v.Lines:
			TextArea(v.words, v.Placeholder, 3, 10).OnSubmit(q.next).Label(say("answer"))
		default:
			hint := v.Placeholder
			if hint == "" && len(v.Choices) > 0 {
				hint = say("orWords")
			}
			TextField(v.words, hint).OnSubmit(q.next).Label(say("answer"))
		}
	})
}
