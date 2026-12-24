package gioform

import (
	"gioui.org/layout"
	"gioui.org/unit"
	"gioui.org/widget/material"
)

// SetAdvancedOpen shows or hides the Field.Advanced fields. The user does
// the same with the row above them, which is labeled Labels.Advanced and,
// while they are hidden, AdvancedSummary.
func (f *Form) SetAdvancedOpen(open bool) {
	f.advanced = open
	f.closeUnseen()
}

// AdvancedOpen reports whether the Field.Advanced fields are shown.
func (f *Form) AdvancedOpen() bool { return f.advanced }

// SetHidden takes the field key out of the form, or puts it back, for a
// field that only matters with some choice in another one. It keeps what
// was typed, but is not checked and is not among the submitted values.
//
// An advanced field that is folded away is still part of the form; one that
// is hidden is not.
func (f *Form) SetHidden(key string, hidden bool) {
	if fs := f.field(key); fs != nil {
		fs.hidden = hidden
		f.closeUnseen()
	}
}

// Hidden reports whether SetHidden took the field key out of the form.
func (f *Form) Hidden(key string) bool {
	fs := f.field(key)
	return fs != nil && fs.hidden
}

// seen reports whether fs is drawn.
func (f *Form) seen(fs *fieldState) bool {
	return !fs.hidden && (!fs.Advanced || f.advanced)
}

// closeUnseen closes the lists of fields that are not drawn, so that they
// do not come back open.
func (f *Form) closeUnseen() {
	for _, fs := range f.fields {
		if !f.seen(fs) {
			fs.open = false
		}
	}
}

// reveal opens the advanced fields when fs is one of them.
func (f *Form) reveal(fs *fieldState) {
	if fs.Advanced && !fs.hidden {
		f.advanced = true
	}
}

// updateAdvanced handles the row above the advanced fields.
func (f *Form) updateAdvanced(gtx layout.Context) {
	if f.advancedBtn.Clicked(gtx) {
		f.SetAdvancedOpen(!f.advanced)
	}
}

// layoutAdvanced draws the row that shows and hides the advanced fields.
func (f *Form) layoutAdvanced(gtx layout.Context) layout.Dimensions {
	th := f.Theme
	text := f.Labels.Advanced
	angle := "▾ "
	if !f.advanced {
		angle = "▸ "
		if f.AdvancedSummary != "" {
			text += ": " + f.AdvancedSummary
		}
	}
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	return material.Clickable(gtx, &f.advancedBtn, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(unit.Dp(4)).Layout(gtx, f.label(angle+text, th.Palette.Accent))
	})
}
