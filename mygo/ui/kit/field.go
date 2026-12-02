// Copyright 2026 Han Li and contributors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//   http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package kit

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// TextFieldSpec describes a Material 3 filled text field, with a label that
// floats above the text, helper and error text, and optional icons.
type TextFieldSpec struct {
	// ID identifies the field among its siblings between builds.
	ID string
	// Label floats above the text once the field has the focus or a text.
	Label string
	// Hint is shown in an empty field that has no label, or that has the focus.
	Hint string
	// Helper is shown below the field.
	Helper string
	// Error is shown below the field instead of the helper, and makes the field
	// the colour of errors.
	Error string
	// Text is where the field keeps its text, for code that reads it when the
	// user asks to save. Without it, the field keeps the text itself and
	// follows Value.
	Text *string
	// Value is the text to show when Text is nil. The field keeps what the user
	// types until the value changes.
	Value string
	// OnChange runs with the text whenever the user changes it.
	OnChange func(text string)
	// OnSubmit runs with the text when the user presses Enter.
	OnSubmit func(text string)
	// OnBlur runs with the text when the field loses the focus.
	OnBlur func(text string)
	// LeadingIcon is an icon before the text.
	LeadingIcon string
	// Trailing builds what is at the end of the field, such as an icon button.
	Trailing func()
	// Lines is the number of lines the field shows at least; 1 for a field with
	// a single line.
	Lines int
	// MaxLines is the number of lines the field grows to before it scrolls.
	MaxLines int
	// Monospace draws the text in the monospaced font.
	Monospace bool
	// Password masks the text in the field and the test/accessibility registry.
	Password bool
	// Dense makes the field lower.
	Dense bool
	// Disabled makes the field inert.
	Disabled bool
	// AutoFocus gives the field the focus when it first appears.
	AutoFocus bool
	// Keyboard is the layout of the on-screen keyboard of a phone or a tablet, the one for text by default: a field that holds an
	// address or a number says so. Desktops type as they do, and ignore it.
	Keyboard ui.KeyboardType
}

// fieldState is what a field keeps between builds.
type fieldState struct {
	text     string
	last     string
	wasFocus bool
	// width is the width in dp that the last frame laid out for the line of the field and its label, or 0 before the first one, and lines
	// how many lines the label of the field takes in it.
	width float32
	lines int
}

// buffer is where the text of the field is: the string the caller gave, or the
// one the field keeps for itself, which follows the value.
func (st *fieldState) buffer(text *string, value string) *string {
	if text != nil {
		return text
	}
	if value != st.last {
		st.text, st.last = value, value
	}
	return &st.text
}

// floatingLabel draws the label of a field at progress from 0, at rest in the middle of the field in the size of its
// line, to 1, small above the line. top is the padding of the field above the room that the label is placed in, and lines
// says how many lines the label takes in a style.
//
// On the way it is the label at rest, drawn smaller by a transform and moved so that it ends where the floating one is.
// A size of its own in every frame would be a font of its own in every frame, whose glyphs the text engine and the
// libraries that draw them keep: a few fields focused left several MB of them behind (docs/en/dev/memory.md).
func floatingLabel(c Ctx, text string, color ui.Color, progress, height, top, textScale float32, lines func(TextStyle) int) {
	big, small := Type(BodyLarge), Type(BodySmall)
	const floatTop = 8
	style, y := small, float32(floatTop)
	var shrink float32 = 1
	if progress != 1 {
		taken := float32(lines(big))
		ratio := small.Size / big.Size
		centred := (height - big.Line*textScale*taken) / 2
		end := floatTop - (big.Line*ratio-small.Line)*textScale*taken/2
		style, y, shrink = big, Lerp(centred, end, progress), Lerp(1, ratio, progress)
	}
	label := Label(c, text, style, color, Lines(lines(style)), Breakable()).Absolute().Top(y - top).Left(0).Right(0).PassThrough()
	if shrink != 1 {
		label.TransformOrigin(0, 0).Scale(shrink, shrink)
	}
}

// TextField is a Material 3 filled text field.
func TextField(c Ctx, f TextFieldSpec) ui.Element {
	cs := c.Colors()
	if hasKey(f.ID) {
		c.Key(f.ID)
	}
	outer := ui.Column(c.Context).Gap(4)
	st := ui.Local(outer, "field", func() fieldState { return fieldState{text: f.Value, last: f.Value} })
	buf := st.buffer(f.Text, f.Value)

	lines := max(1, f.Lines)
	maxLines := max(lines, f.MaxLines)
	single := lines == 1 && maxLines == 1
	style := Type(BodyLarge)
	if f.Monospace || f.Dense {
		style = Type(BodyMedium)
	}
	hasLabel := f.Label != "" && !f.Dense
	hasError := f.Error != ""
	scale := c.Env.Theme.TextScale
	height := float32(56)
	padding := []float32{0, 16}
	// The label floats over the line, which it is a little over, by 2 dp at 100 %: the room above the line is that of the label, which
	// is as high as its text is, and not a fixed 22 dp, in which the label of a text of 200 % was drawn over the line.
	smallLine := Type(BodySmall).Line * scale
	// The label is copy, and goes on as many lines as it needs in the room of the line of the field: a text that is wider than any font
	// makes a label wider than the field at 200 % ("Project directory" wants 252 dp of the 232 that the dialog that uses a version in a
	// project has), and a label that is cut is not read. The room is that of the last frame, as the field is laid out by its parent.
	labelLines := func(label TextStyle) int {
		if st.width <= 0 {
			return 1
		}
		natural, _ := c.MeasureText(0, ui.Span{Text: f.Label, Size: label.Size * scale, Weight: label.Weight})
		if natural <= st.width {
			return 1
		}
		return max(1, int(math.Ceil(float64(natural/st.width))))
	}
	floatLines, restLines := 1, 1
	if hasLabel {
		floatLines, restLines = labelLines(Type(BodySmall)), labelLines(Type(BodyLarge))
		if st.lines != floatLines {
			st.lines = floatLines
			c.Invalidate()
		}
	}
	switch {
	case f.Dense:
		height = 48
		padding = []float32{12, 16}
	case hasLabel && single:
		padding = []float32{6 + smallLine*float32(floatLines), 16, 10, 16}
		// The field is as high as its label and its line need, which is 56 dp at 100 %.
		height = max(height, padding[0]+style.Line*scale+padding[2])
		// The label at rest is set larger, and may take more lines than the floating one.
		height = max(height, Type(BodyLarge).Line*scale*float32(restLines)+12)
	case hasLabel:
		padding = []float32{8 + smallLine*float32(floatLines), 16, 8, 16}
	case !single:
		padding = []float32{16, 16}
	}
	node := c.Env.Reg.Add(Node{
		Role: RoleTextField, Name: firstNonEmpty(f.Label, f.Hint), Enabled: !f.Disabled, Text: fieldText(f.Password, *buf),
		Value: func() string { return fieldText(f.Password, *buf) },
		Click: func() {},
		Fill: func(text string, submit bool) {
			*buf = text
			if f.OnChange != nil {
				f.OnChange(text)
			}
			if submit && f.OnSubmit != nil {
				f.OnSubmit(text)
			}
		},
	})
	return outer.Children(func() {
		var input ui.Element
		box := ui.Row(c.Context).AlignItems(ui.Center)
		focused := st.wasFocus
		raised := focused || *buf != ""
		motion := c.Env.Theme.Motion
		labelProgress := box.AnimateTo("label", Flag(raised && hasLabel), motion.FastSpatial.Anim())
		focusProgress := box.AnimateTo("focus", Flag(focused), motion.FastEffects.Anim())

		container, content, labelColor := cs.SurfaceContainerHighest, cs.OnSurface, cs.OnSurfaceVariant
		if f.Disabled {
			container = cs.OnSurface.Alpha(0.04)
			content = cs.OnSurface.Alpha(0.38)
			labelColor = content
		}
		switch {
		case hasError:
			labelColor = cs.Error
		case focused:
			labelColor = cs.Primary
		}
		box.Padding(padding...).Gap(12).Radius(CornerMedium).Background(container).TextColor(content).
			FontSize(style.Size * scale).FixedLineHeight(style.Line * scale)
		if single {
			box.Height(height)
		} else {
			box.MinHeight(height)
		}
		box.Children(func() {
			if f.LeadingIcon != "" {
				Icon(c, f.LeadingIcon, 24, cs.OnSurfaceVariant, 0)
			}
			// The line of text and the label are in the room that the icons before and after them leave: the label is as wide as the
			// line, where it rests, too, and not as wide as the field, under the button at its end.
			ui.Column(c.Context).Grow(1).Shrink(1).MinWidth(0).AlignSelf(ui.Stretch).Justify(ui.Center).Children(func() {
				if single {
					input = ui.TextInputBase(c.Context, buf)
				} else {
					input = ui.TextAreaBase(c.Context, buf).Lines(lines, maxLines)
				}
				input.MinWidth(0).Label(firstNonEmpty(f.Label, f.Hint))
				keyboardTraits(input).Keyboard(f.Keyboard)
				if f.Password {
					input.Password()
				}
				input.Draw(func(_ *ui.Painter, r ui.Rect) { st.width = r.W })
				if c.Env.Reg.CollectText {
					// The line of text is what the label must stay clear of, and the census asks where it is. A field that is empty
					// has no text for the label to be drawn over, and the hint is the text that the line shows in its place.
					shown := fieldText(f.Password, *buf)
					if shown == "" && f.Hint != "" && (!hasLabel || focused) {
						shown = f.Hint
					}
					line := c.Env.Reg.Add(Node{Role: RoleInput, Name: firstNonEmpty(f.Label, f.Hint), Text: shown, Enabled: !f.Disabled})
					input.DrawOver(func(p *ui.Painter, r ui.Rect) { line.Rect, line.Seen = r, intersection(r, p.Visible()) })
				}
				if f.Monospace {
					input.Font(MonoFamilies)
				}
				if f.Disabled {
					input.Disabled(true)
				}
				if f.Hint != "" && (!hasLabel || focused) {
					input.Placeholder(f.Hint)
				}
				if f.AutoFocus {
					input.AutoFocus()
				}
				if f.OnChange != nil {
					input.OnChange(func() { f.OnChange(*buf) })
				}
				if f.OnSubmit != nil && single {
					input.OnSubmit(func() { f.OnSubmit(*buf) })
				}
				if hasLabel {
					// The floating label. It is placed from the top of the field, and this room begins below the padding of it; at rest it is
					// centred, and both go on as many lines as they need, which the room of the field leaves.
					floatingLabel(c, f.Label, labelColor, labelProgress, height, padding[0], scale, labelLines)
				}
			})
			if f.Trailing != nil {
				f.Trailing()
			}
		})
		focusedNow := input.Focused()
		if st.wasFocus && !focusedNow && f.OnBlur != nil {
			f.OnBlur(*buf)
		}
		if focusedNow != st.wasFocus {
			st.wasFocus = focusedNow
			c.Invalidate()
		}
		// A click anywhere in the field focuses the text, which only covers a
		// part of the field.
		if box.Clicked() {
			input.Focus()
		}
		// The outline: none at rest, 2 dp when focused, the error colour when
		// there is an error.
		rest := cs.Primary.Alpha(focusProgress)
		box.DrawOver(func(p *ui.Painter, r ui.Rect) {
			node.Rect = r
			radii := Uniform(CornerMedium)
			switch {
			case hasError && focusedNow:
				strokeRRect(p, r, radii, 2, cs.Error)
			case hasError:
				strokeRRect(p, r, radii, 1, cs.Error)
			default:
				strokeRRect(p, r, radii, 2*focusProgress, rest)
			}
		})
		if note := firstNonEmpty(f.Error, f.Helper); note != "" {
			noteColor := cs.OnSurfaceVariant
			if hasError {
				noteColor = cs.Error
			}
			Label(c, note, Type(BodySmall), noteColor).Margin(0, 16, 0, 16)
		}
	})
}

// fieldText is what the registry exposes for a field: a password's value must
// never appear in tests, screenshots or the accessibility text collected there.
func fieldText(password bool, text string) string {
	if password && text != "" {
		return "••••"
	}
	return text
}

// keyboardTraits tells the on-screen keyboards of phones not to capitalize what a field holds, nor to correct it, and returns the
// input. What the fields of the application hold is names, versions, addresses and paths, which a keyboard that capitalizes the
// first letter ("Https://") or corrects a word that it does not know does harm to, and which the web interface sets
// autocapitalize="off" and spellcheck="false" on. On Android, a plain field is given the capitalization of sentences and the
// corrections that the keyboard has, so the application has to turn them off. Desktops type as they do, and ignore them.
func keyboardTraits(input ui.Element) ui.Element {
	return input.Capitalize(ui.CapitalizeNone).Autocorrect(false)
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

// SearchBarSpec describes a search bar.
type SearchBarSpec struct {
	// ID identifies the bar among its siblings between builds.
	ID string
	// Hint is shown while the bar is empty.
	Hint string
	// Text is where the bar keeps its text; without it the bar keeps the text
	// itself and follows Value.
	Text *string
	// Value is the text to show when Text is nil.
	Value string
	// OnChange runs with the text whenever the user changes it.
	OnChange func(text string)
	// ClearTooltip names the clear button.
	ClearTooltip string
}

// SearchBar is a Material 3 search bar: a pill with a search icon, the text and a
// button that clears it.
func SearchBar(c Ctx, s SearchBarSpec) ui.Element {
	cs := c.Colors()
	if hasKey(s.ID) {
		c.Key(s.ID)
	}
	box := ui.Row(c.Context).AlignItems(ui.Center)
	st := ui.Local(box, "field", func() fieldState { return fieldState{text: s.Value, last: s.Value} })
	buf := st.buffer(s.Text, s.Value)
	node := c.Env.Reg.Add(Node{
		Role: RoleTextField, Name: s.Hint, Enabled: true, Text: *buf,
		Value: func() string { return *buf },
		Click: func() {},
		Fill: func(text string, _ bool) {
			*buf = text
			if s.OnChange != nil {
				s.OnChange(text)
			}
		},
	})
	scale := c.Env.Theme.TextScale
	style := Type(BodyLarge)
	focusProgress := box.AnimateTo("focus", Flag(st.wasFocus), c.Env.Theme.Motion.FastEffects.Anim())
	box.Height(56).Padding(0, 4, 0, 16).Gap(16).Radius(CornerFull).Background(cs.SurfaceContainerHigh).
		TextColor(cs.OnSurface).FontSize(style.Size * scale).FixedLineHeight(style.Line * scale)
	var input ui.Element
	box.Children(func() {
		Icon(c, "search", 24, cs.OnSurfaceVariant, 0)
		input = ui.TextInputBase(c.Context, buf).Grow(1).Shrink(1).Label(s.Hint)
		keyboardTraits(input)
		if s.Hint != "" {
			input.Placeholder(s.Hint)
		}
		if s.OnChange != nil {
			input.OnChange(func() { s.OnChange(*buf) })
		}
		if *buf != "" {
			IconButton(c, IconButtonSpec{
				ID: "clear", Icon: "close", Tooltip: s.ClearTooltip,
				OnClick: func() {
					*buf = ""
					if s.OnChange != nil {
						s.OnChange("")
					}
				},
			})
		}
	})
	focused := input.Focused()
	if focused != st.wasFocus {
		st.wasFocus = focused
		c.Invalidate()
	}
	if box.Clicked() {
		input.Focus()
	}
	ring := cs.Primary.Alpha(focusProgress)
	return box.DrawOver(func(p *ui.Painter, r ui.Rect) {
		node.Rect = r
		strokeRRect(p, r, Uniform(r.H/2), 2*focusProgress, ring)
	})
}
