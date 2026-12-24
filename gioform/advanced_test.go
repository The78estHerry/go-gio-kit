package gioform

import (
	"errors"
	"image"
	"testing"
	"time"

	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

// measure draws one frame and returns the size of the form.
func measure(r *input.Router, f *Form) layout.Dimensions {
	gtx := layout.Context{Ops: new(op.Ops), Source: r.Source(), Now: time.Now(),
		Constraints: layout.Constraints{Max: image.Pt(500, 2000)}, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}}
	d := f.Layout(gtx)
	r.Frame(gtx.Ops)
	return d
}

func advancedForm() *Form {
	return New(NewTheme(false), []Field{
		{Key: "name", Label: "Name"},
		{Key: "env", Label: "Env", Advanced: true, Default: "X", Validate: func(s string) error {
			if s == "bad" {
				return errors.New("no")
			}
			return nil
		}},
		{Key: "auth", Label: "Auth", Type: Select, Advanced: true, Default: "a", Choices: []Option{{Value: "a", Label: "A"}}},
	})
}

func TestAdvancedFolds(t *testing.T) {
	var r input.Router
	f := advancedForm()
	closed := measure(&r, f)
	f.SetAdvancedOpen(true)
	if open := measure(&r, f); open.Size.Y <= closed.Size.Y {
		t.Errorf("open %v is not taller than closed %v", open.Size, closed.Size)
	}
	f.field("auth").open = true
	f.SetAdvancedOpen(false)
	if f.field("auth").open {
		t.Error("the list stays open in a folded field")
	}
	f.SetText("env", "Y")
	f.trySubmit()
	if v, ok := f.Submitted(); !ok || v.Text("env") != "Y" || v.Text("auth") != "a" {
		t.Error("folded fields must be submitted")
	}
}

func TestAdvancedOpensOnError(t *testing.T) {
	f := advancedForm()
	f.SetText("env", "bad")
	f.trySubmit()
	if _, ok := f.Submitted(); ok || !f.AdvancedOpen() {
		t.Error("an invalid folded field must stop the form and unfold")
	}
	f.SetAdvancedOpen(false)
	f.SetError("env", "")
	if f.AdvancedOpen() {
		t.Error("clearing an error unfolds")
	}
	f.SetError("env", "no")
	if !f.AdvancedOpen() {
		t.Error("SetError must unfold")
	}
	f.SetAdvancedOpen(false)
	f.Focus("env")
	var r input.Router
	frame(&r, f)
	frame(&r, f)
	if !f.AdvancedOpen() || !r.Source().Focused(f.field("env").focusTag()) {
		t.Error("Focus must unfold and focus the field")
	}
}

func TestHiddenField(t *testing.T) {
	var r input.Router
	f := New(NewTheme(false), []Field{{Key: "a", Label: "A"}, {Key: "b", Label: "B", Required: true}, {Key: "s", Label: "S", Type: Secret}})
	f.SetText("b", "kept")
	f.Focus("b")
	frame(&r, f)
	frame(&r, f)
	all := measure(&r, f)
	f.SetHidden("b", true)
	f.SetHidden("s", true)
	frame(&r, f)
	if got := measure(&r, f); got.Size.Y >= all.Size.Y || !f.Hidden("b") {
		t.Error("the field is still drawn")
	}
	if r.Source().Focused(f.field("b").focusTag()) {
		t.Error("a hidden field keeps the focus")
	}
	r.Queue(key.EditEvent{Text: "x"})
	frame(&r, f)
	f.SetText("b", "")
	f.SetDisabled("b", "why")
	if f.disabledReason() != "" {
		t.Error("a hidden field must not block submitting")
	}
	f.trySubmit()
	v, ok := f.Submitted()
	if !ok || v.Text("b") != "" {
		t.Error("a hidden required field must not block or be submitted")
	}
	if s := v.Secret("s"); s != nil && len(s.Bytes()) != 0 {
		t.Error("a hidden secret was submitted")
	}
	v.Wipe()
	f.SetDisabled("b", "")
	f.SetText("b", "kept")
	f.SetHidden("b", false)
	if f.Text("b") != "kept" {
		t.Error("the text is lost")
	}
}
