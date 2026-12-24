package gioform

import (
	"gioui.org/layout"
	"gioui.org/unit"
	"gioui.org/widget"
)

// Rows of an open list that do more than pick an option: the buttons of
// Option.Actions and the Add row of Field.AddInList.

// actKey names the button of action id in the row of option value.
func actKey(value, id string) string { return value + "\x00" + id }

// action returns the button of one action.
func (fs *fieldState) action(value, id string) *widget.Clickable {
	k := actKey(value, id)
	c := fs.acts[k]
	if c == nil {
		if fs.acts == nil {
			fs.acts = map[string]*widget.Clickable{}
		}
		c = new(widget.Clickable)
		fs.acts[k] = c
	}
	return c
}

// addInList reports whether the open list ends with the Add row.
func (fs *fieldState) addInList() bool {
	return fs.Type == Select && fs.Add != "" && fs.AddExternal && fs.AddInList
}

// rows returns the number of rows of the open list.
func (fs *fieldState) rows() int {
	n := len(fs.visible())
	if fs.addInList() {
		n++
	}
	return n
}

// updateActions handles the buttons in the rows of the open list.
func (f *Form) updateActions(gtx layout.Context, fs *fieldState) {
	for _, o := range fs.Choices {
		for _, a := range o.Actions {
			if fs.action(o.Value, a.ID).Clicked(gtx) && a.Disabled == "" {
				fs.acted, fs.open = &[2]string{o.Value, a.ID}, false
			}
		}
	}
}

// withActions draws row and the buttons of option oi after it.
func (f *Form) withActions(gtx layout.Context, fs *fieldState, oi int, row layout.Widget) layout.Dimensions {
	o := fs.Choices[oi]
	if len(o.Actions) == 0 {
		return row(gtx)
	}
	children := []layout.FlexChild{layout.Flexed(1, row)}
	for _, a := range o.Actions {
		children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: 3, Bottom: 3, Left: 3, Right: 3}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				c := fs.action(o.Value, a.ID)
				dims := f.smallButton(gtx, c, a.Label, a.Disabled == "", f.Theme.Palette.Accent)
				if a.Disabled != "" && c.Hovered() {
					f.warnTip(gtx, a.Disabled, dims)
				}
				return dims
			})
		}))
	}
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx, children...)
}

// layoutAddRow draws the Add button as the last row of the list.
func (f *Form) layoutAddRow(gtx layout.Context, fs *fieldState) layout.Dimensions {
	return fs.add.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return layout.Background{}.Layout(gtx,
			f.highlight(fs.hl == len(fs.visible()) || fs.add.Hovered()),
			func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: unit.Dp(8), Bottom: unit.Dp(8), Left: 10, Right: 10}.Layout(gtx,
					f.label(fs.Add, f.Theme.Palette.Accent))
			})
	})
}

// OptionActed reports once that the button of an Option.Actions was
// clicked: the option's value and the action's ID.
func (f *Form) OptionActed(key string) (option, action string, ok bool) {
	fs := f.field(key)
	if fs == nil || fs.acted == nil {
		return "", "", false
	}
	a := *fs.acted
	fs.acted = nil
	return a[0], a[1], true
}

// Text returns what a field holds now, for example to fill in another form
// made from it. A Secret or NewSecret field always gives "": read those
// from Submitted.
func (f *Form) Text(key string) string {
	fs := f.field(key)
	if fs == nil || fs.secret() {
		return ""
	}
	return fs.value()
}
