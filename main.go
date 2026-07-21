// chromakey-screen: a generic solid-color background window for chroma key
// passthrough (WiVRn etc.). Single binary, Wayland with X11 fallback (Gio).
//
// Usage:
//
//	chromakey-screen [-color '#RRGGBB']
//
// The last used color is persisted to ~/.config/chromakey-screen/color.
// Click the background (or press Tab) to toggle the color picker panel,
// press Escape to quit.
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"strings"

	"gioui.org/app"
	"gioui.org/font/gofont"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

const defaultHex = "#00FF00"

var debug = os.Getenv("CHROMAKEY_DEBUG") != ""

var presets = []string{
	"#00FF00", // chroma green
	"#0000FF", // chroma blue
	"#FF00FF", // magenta
	"#FF0000",
	"#00FFFF",
	"#000000",
	"#FFFFFF",
}

func configPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.Getenv("HOME")
	}
	return filepath.Join(dir, "chromakey-screen", "color")
}

func loadColor() string {
	b, err := os.ReadFile(configPath())
	if err != nil {
		return defaultHex
	}
	if _, err := parseHex(strings.TrimSpace(string(b))); err != nil {
		return defaultHex
	}
	return strings.TrimSpace(string(b))
}

func saveColor(hex string) {
	p := configPath()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return
	}
	_ = os.WriteFile(p, []byte(hex+"\n"), 0o644)
}

func parseHex(s string) (color.NRGBA, error) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(s) != 6 {
		return color.NRGBA{}, fmt.Errorf("expected #RRGGBB, got %q", s)
	}
	var r, g, b uint8
	if _, err := fmt.Sscanf(s, "%02x%02x%02x", &r, &g, &b); err != nil {
		return color.NRGBA{}, err
	}
	return color.NRGBA{R: r, G: g, B: b, A: 255}, nil
}

func toHex(c color.NRGBA) string {
	return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
}

// hsvToRGB converts h, s, v in [0, 1] to 8-bit RGB.
func hsvToRGB(h, s, v float64) (uint8, uint8, uint8) {
	h = math.Mod(h, 1)
	if h < 0 {
		h++
	}
	i := int(h * 6)
	f := h*6 - float64(i)
	p := v * (1 - s)
	q := v * (1 - f*s)
	t := v * (1 - (1-f)*s)
	var r, g, b float64
	switch i % 6 {
	case 0:
		r, g, b = v, t, p
	case 1:
		r, g, b = q, v, p
	case 2:
		r, g, b = p, v, t
	case 3:
		r, g, b = p, q, v
	case 4:
		r, g, b = t, p, v
	case 5:
		r, g, b = v, p, q
	}
	return uint8(r*255 + 0.5), uint8(g*255 + 0.5), uint8(b*255 + 0.5)
}

func rgbToHSV(c color.NRGBA) (h, s, v float64) {
	r := float64(c.R) / 255
	g := float64(c.G) / 255
	b := float64(c.B) / 255
	max := math.Max(r, math.Max(g, b))
	min := math.Min(r, math.Min(g, b))
	v = max
	d := max - min
	if max > 0 {
		s = d / max
	}
	if d > 0 {
		switch max {
		case r:
			h = (g - b) / d
			if g < b {
				h += 6
			}
		case g:
			h = (b-r)/d + 2
		case b:
			h = (r-g)/d + 4
		}
		h /= 6
	}
	return
}

type ui struct {
	theme *material.Theme

	// Current color as HSV in [0, 1].
	h, s, v float64

	showPanel bool

	bgTag    struct{}
	panelTag struct{}

	hSlider, sSlider, vSlider widget.Float

	hexEd      widget.Editor
	presetBtns []widget.Clickable
	hideBtn    widget.Clickable
}

func newUI(initial color.NRGBA) *ui {
	th := material.NewTheme()
	th.Shaper = text.NewShaper(text.WithCollection(gofont.Collection()))
	u := &ui{
		theme:      th,
		showPanel:  true,
		presetBtns: make([]widget.Clickable, len(presets)),
	}
	u.hexEd.SingleLine = true
	u.hexEd.Submit = true
	u.h, u.s, u.v = rgbToHSV(initial)
	u.syncSliders()
	u.hexEd.SetText(toHex(initial))
	return u
}

func (u *ui) syncSliders() {
	u.hSlider.Value = float32(u.h)
	u.sSlider.Value = float32(u.s)
	u.vSlider.Value = float32(u.v)
}

func (u *ui) color() color.NRGBA {
	r, g, b := hsvToRGB(u.h, u.s, u.v)
	return color.NRGBA{R: r, G: g, B: b, A: 255}
}

// setColor updates the current color from a source other than the hex
// editor, keeping the editor text and the saved config in sync.
func (u *ui) setColor(c color.NRGBA) {
	u.h, u.s, u.v = rgbToHSV(c)
	u.syncSliders()
	u.onChanged()
}

func (u *ui) onChanged() {
	hex := toHex(u.color())
	u.hexEd.SetText(hex)
	saveColor(hex)
}

func (u *ui) frame(gtx layout.Context) {
	// Background fill + toggle/quit input over the whole window.
	paint.Fill(gtx.Ops, u.color())
	bgArea := clip.Rect(image.Rectangle{Max: gtx.Constraints.Max}).Push(gtx.Ops)
	event.Op(gtx.Ops, &u.bgTag)
	bgArea.Pop()
	gtx.Execute(key.FocusCmd{Tag: &u.bgTag})
	for {
		ev, ok := gtx.Event(
			pointer.Filter{Target: &u.bgTag, Kinds: pointer.Press},
			key.Filter{Focus: &u.bgTag, Name: key.NameTab},
			key.Filter{Focus: &u.bgTag, Name: key.NameEscape},
		)
		if !ok {
			break
		}
		switch ev := ev.(type) {
		case pointer.Event:
			// Clicks over the panel also reach this fullscreen handler
			// (with unreliable positions), so the background only ever
			// shows the panel; hiding is done with the Hide button.
			if debug {
				fmt.Fprintf(os.Stderr, "bg pointer kind=%v pos=%v showPanel=%v\n", ev.Kind, ev.Position, u.showPanel)
			}
			if ev.Kind == pointer.Press && !u.showPanel {
				u.showPanel = true
			}
		case key.Event:
			if ev.State != key.Press {
				break
			}
			switch ev.Name {
			case key.NameTab:
				u.showPanel = !u.showPanel
			case key.NameEscape:
				os.Exit(0)
			}
		}
	}

	if u.showPanel {
		layout.UniformInset(unit.Dp(16)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.NW.Layout(gtx, u.layoutPanel)
		})
	}
}

func (u *ui) layoutPanel(gtx layout.Context) layout.Dimensions {
	inset := layout.UniformInset(unit.Dp(12))
	macro := op.Record(gtx.Ops)
	dims := inset.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		// Fixed panel width, large enough for comfortable slider drags in VR.
		gtx.Constraints.Min.X = gtx.Dp(300)
		gtx.Constraints.Max.X = gtx.Dp(300)
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(u.layoutSwatch),
			layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return u.layoutSlider(gtx, "Hue", &u.hSlider, &u.h)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return u.layoutSlider(gtx, "Saturation", &u.sSlider, &u.s)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return u.layoutSlider(gtx, "Value", &u.vSlider, &u.v)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
			layout.Rigid(u.layoutHexRow),
			layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
			layout.Rigid(u.layoutPresets),
			layout.Rigid(layout.Spacer{Height: unit.Dp(8)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				if u.hideBtn.Clicked(gtx) {
					u.showPanel = false
				}
				return material.Button(u.theme, &u.hideBtn, "Hide (click background to reopen)").Layout(gtx)
			}),
		)
	})
	call := macro.Stop()

	// Panel background; also swallow clicks so they do not toggle the panel.
	rect := image.Rectangle{Max: dims.Size}
	rr := clip.UniformRRect(rect, gtx.Dp(8))
	defer rr.Push(gtx.Ops).Pop()
	paint.Fill(gtx.Ops, color.NRGBA{R: 30, G: 30, B: 30, A: 230})
	event.Op(gtx.Ops, &u.panelTag)
	for {
		_, ok := gtx.Event(pointer.Filter{Target: &u.panelTag, Kinds: pointer.Press})
		if !ok {
			break
		}
	}
	call.Add(gtx.Ops)
	return dims
}

// layoutSwatch shows the current color as a wide bar.
func (u *ui) layoutSwatch(gtx layout.Context) layout.Dimensions {
	sz := image.Pt(gtx.Constraints.Max.X, gtx.Dp(40))
	defer clip.UniformRRect(image.Rectangle{Max: sz}, gtx.Dp(4)).Push(gtx.Ops).Pop()
	paint.Fill(gtx.Ops, u.color())
	return layout.Dimensions{Size: sz}
}

// layoutSlider lays out one labeled HSV slider and applies user changes.
// The standard slider widget handles its own pointer input, which stays
// reliable under VR compositors (unlike custom position-based picking).
func (u *ui) layoutSlider(gtx layout.Context, label string, f *widget.Float, val *float64) layout.Dimensions {
	if f.Value != float32(*val) {
		*val = float64(f.Value)
		u.onChanged()
	}
	lbl := material.Body1(u.theme, fmt.Sprintf("%s  %.3f", label, *val))
	lbl.Color = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(lbl.Layout),
		layout.Rigid(material.Slider(u.theme, f).Layout),
	)
}

func (u *ui) layoutHexRow(gtx layout.Context) layout.Dimensions {
	for {
		ev, ok := u.hexEd.Update(gtx)
		if !ok {
			break
		}
		if _, ok := ev.(widget.SubmitEvent); ok {
			if c, err := parseHex(u.hexEd.Text()); err == nil {
				u.setColor(c)
			} else {
				u.hexEd.SetText(toHex(u.color()))
			}
		}
	}
	return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			sz := image.Pt(gtx.Dp(28), gtx.Dp(28))
			defer clip.UniformRRect(image.Rectangle{Max: sz}, gtx.Dp(4)).Push(gtx.Ops).Pop()
			paint.Fill(gtx.Ops, u.color())
			return layout.Dimensions{Size: sz}
		}),
		layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			ed := material.Editor(u.theme, &u.hexEd, defaultHex)
			ed.Color = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
			ed.HintColor = color.NRGBA{R: 160, G: 160, B: 160, A: 255}
			return ed.Layout(gtx)
		}),
	)
}

func (u *ui) layoutPresets(gtx layout.Context) layout.Dimensions {
	children := make([]layout.FlexChild, 0, len(presets)*2)
	for i, hex := range presets {
		c, _ := parseHex(hex)
		btn := &u.presetBtns[i]
		if btn.Clicked(gtx) {
			u.setColor(c)
		}
		if i > 0 {
			children = append(children, layout.Rigid(layout.Spacer{Width: unit.Dp(6)}.Layout))
		}
		children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return btn.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				sz := image.Pt(gtx.Dp(34), gtx.Dp(34))
				defer clip.UniformRRect(image.Rectangle{Max: sz}, gtx.Dp(4)).Push(gtx.Ops).Pop()
				paint.Fill(gtx.Ops, c)
				return layout.Dimensions{Size: sz}
			})
		}))
	}
	return layout.Flex{Axis: layout.Horizontal}.Layout(gtx, children...)
}

func run(w *app.Window, initial color.NRGBA) error {
	u := newUI(initial)
	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			u.frame(gtx)
			e.Frame(gtx.Ops)
		}
	}
}

func main() {
	colorFlag := flag.String("color", "", "initial color as #RRGGBB (overrides the saved color)")
	flag.Parse()

	hex := loadColor()
	if *colorFlag != "" {
		hex = *colorFlag
	}
	initial, err := parseHex(hex)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid color %q: %v\n", hex, err)
		os.Exit(2)
	}

	go func() {
		w := new(app.Window)
		w.Option(app.Title("Chroma Key Screen"), app.Size(unit.Dp(800), unit.Dp(500)))
		if err := run(w, initial); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}()
	app.Main()
}
