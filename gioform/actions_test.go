package gioform

import (
	"testing"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
)

func actionForm() *Form {
	return New(NewTheme(false), []Field{
		{Key: "svc", Label: "Service", Type: Select, Default: "a", Add: "+ New", AddExternal: true, AddInList: true,
			Choices: []Option{{Value: "a", Label: "A", Fixed: true}, {Value: "b", Label: "B", Actions: []OptionAction{
				{ID: "edit", Label: "Edit"}, {ID: "remove", Label: "Remove", Disabled: "in use"}}}}},
		{Key: "name", Label: "Name"}, {Key: "token", Label: "Token", Type: Secret},
	})
}

// press clicks at x, y as the mouse does, over several frames.
func press(r *input.Router, f *Form, x, y float32) {
	at := f32.Pt(x, y)
	r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: at})
	frame(r, f)
	r.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: at})
	frame(r, f)
	r.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: at})
	frame(r, f)
	frame(r, f)
}

// sweep opens the list and clicks at x on every height until hit is true.
func sweep(f *Form, x float32, hit func() bool) bool {
	for y := float32(60); y < 260; y += 6 {
		var r input.Router
		f.field("svc").choice.Value = "a"
		f.field("svc").openList(false)
		frame(&r, f)
		frame(&r, f)
		press(&r, f, x, y)
		if hit() {
			return true
		}
	}
	return false
}

func TestOptionActions(t *testing.T) {
	f := actionForm()
	var got [2]string
	acted := func() bool {
		o, a, ok := f.OptionActed("svc")
		got = [2]string{o, a}
		return ok
	}
	found := false
	for x := float32(495); x > 250 && !found; x -= 15 {
		found = sweep(f, x, acted)
	}
	if !found || got != [2]string{"b", "edit"} {
		t.Fatalf("no click reached Edit first (Remove is disabled): %v %v", found, got)
	}
	if f.Choice("svc") != "a" || f.field("svc").open {
		t.Error("an action must close the list and keep the value")
	}
	if acted() {
		t.Error("OptionActed must report once")
	}
}

func TestAddInList(t *testing.T) {
	f := actionForm()
	if !sweep(f, 40, func() bool { return f.AddRequested("svc") }) {
		t.Fatal("no click reached the Add row")
	}
	if f.field("svc").open {
		t.Error("the Add row must close the list")
	}
	// With the keyboard: down past the options, then Enter.
	var r input.Router
	fs := f.field("svc")
	fs.choice.Value = "a"
	fs.openList(false)
	r.Source().Execute(key.FocusCmd{Tag: &fs.box})
	frame(&r, f)
	for _, n := range []key.Name{key.NameDownArrow, key.NameDownArrow, key.NameReturn} {
		r.Queue(key.Event{Name: n, State: key.Press})
		frame(&r, f)
	}
	if !f.AddRequested("svc") {
		t.Error("the keyboard cannot reach the Add row")
	}
}

func TestText(t *testing.T) {
	f := actionForm()
	f.SetText("name", "n")
	f.SetText("token", "test-token-not-real")
	if f.Text("name") != "n" || f.Text("svc") != "a" {
		t.Error("Text must give the current value")
	}
	if f.Text("token") != "" || f.Text("none") != "" {
		t.Error("Text must not give a secret")
	}
}
