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

package picture

// The map of an environment in three planes, one over another: the projects, the
// versions that they use and the plugins. It turns when it is dragged, keeps
// turning for a moment when it is let go, lights what a node is linked to while
// the pointer or the keyboard is on it, and opens what is pressed. The arrows of
// the keyboard move between the nodes, and Enter opens one.

import (
	"cmp"
	"math"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/core/scene"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
	"github.com/version-fox/vfox-plus/mygo/ui/shapes"
)

const (
	planeHalfW = 3.6
	planeHalfD = 1.2
	// planeCorner is the radius of the corners of a plane.
	planeCorner = 0.45
	planeGap    = 1.35
	// The nodes stay within these distances of the middle of their plane.
	nodeSpreadX = 3.1
	nodeSpreadZ = 0.85
	// nodeRise is how far over its plane a node stands.
	nodeRise = 0.24
	// nodeSize is the width of a node in dp, and atlasMargin the room over and
	// under the planes.
	nodeSize    = 30
	atlasMargin = 22

	atlasYaw   = -0.3
	atlasPitch = 0.46
	// How far the view turns each way from where it starts, and how low and high
	// it is seen from.
	atlasYawRange  = 1.0
	atlasPitchLow  = 0.22
	atlasPitchHigh = 0.95
	// atlasCaption is the size of a name, and atlasRuneWidth the width of a
	// character of it, before the text of the interface scales them.
	atlasCaption    = 11
	atlasRuneWidth  = 6.4
	atlasLabelRunes = 16
	// pillPadding is the room of a pill of a version beyond its text, and
	// nameGap the room between two names.
	pillPadding = 18
	nameGap     = 2
)

// AtlasSpec describes a map.
type AtlasSpec struct {
	// ID identifies the picture among its siblings between builds.
	ID string
	// Map is what the picture shows.
	Map scene.Map
	// Planes name the planes from the top: projects, versions and plugins.
	Planes [3]string
	// Global names the node of the versions that new shells use.
	Global string
	// Description names the picture for assistive technology, and Describe a
	// node of it.
	Description string
	Describe    func(scene.Node) string
	// OnOpen opens what a node stands for.
	OnOpen func(scene.Node)
	// Height is the height of the picture in dp; 380 by default, and 300 where
	// it is narrow.
	Height float32
	// Sideways turns the picture sideways only, as a finger drags it, so that a
	// swipe up or down on it scrolls what holds it.
	Sideways bool
}

// atlasState is what a map remembers between builds.
type atlasState struct {
	turn turn
	// selected is the node that the keyboard is on.
	selected string
	// byKeys is whether an arrow moved it since the pointer last pressed the map,
	// which shows it even where the pointer gave the map the focus.
	byKeys bool
}

// look is how a node shows: how far it grew as the one that is pointed at, and
// how far it faded as one that is not linked to it.
type look struct{ grow, fade float32 }

// atlas is what one painting of the map draws.
type atlas struct {
	spec       AtlasSpec
	nodes      map[string]scene.Node
	looks      map[string]look
	yaw, pitch float32
	// lit is the node that is pointed at, or that the keyboard is on, and
	// lineage the nodes that it is linked to.
	lit     string
	lineage map[string]bool
	// ring is the node that has the ring of the keyboard focus.
	ring  string
	still bool
	// text scales the text of the picture.
	text float32
}

// Atlas is the map of an environment.
func Atlas(k kit.Ctx, s AtlasSpec) ui.Element {
	k.Key(s.ID)
	el := ui.Box(k.Context).FillWidth().Cursor(ui.CursorGrab).Focusable().FocusRing(false)
	memory := ui.Local(el, "atlas", func() atlasState { return atlasState{turn: turn{pitch: atlasPitch}} })
	height := s.Height
	if height == 0 {
		height = 380
		if width, _ := k.Size(); width < narrowPicture {
			height = 300
		}
	}
	el.Height(height)
	a := &atlas{
		spec: s, nodes: make(map[string]scene.Node, len(s.Map.Nodes)),
		still: k.Theme().Still(k.Preferences().ReduceMotion), text: textScale(k),
	}
	for _, n := range s.Map.Nodes {
		a.nodes[n.ID] = n
	}
	a.yaw, a.pitch = memory.turn.follow(k, el, turnLimits{yaw: atlasYawRange, low: atlasPitchLow, high: atlasPitchHigh}, s.Sideways)

	if _, ok := a.nodes[memory.selected]; !ok && len(s.Map.Nodes) > 0 {
		memory.selected = s.Map.Nodes[0].ID
	}
	if el.Pressed() {
		memory.byKeys = false
	}
	if a.move(el, memory) {
		memory.byKeys = true
	}
	open := func(id string) {
		if node, ok := a.nodes[id]; ok && s.OnOpen != nil {
			s.OnOpen(node)
		}
	}
	// The node under the pointer, of the view as it was drawn last.
	x, y, over := el.PointerPosition()
	hovered := ""
	if over {
		box := el.LayoutBounds()
		hovered = a.nodeAt(x, y, ui.Rect{W: box.W, H: box.H})
		if hovered != "" && !el.Pressed() {
			el.Cursor(ui.CursorPointer)
		}
	}
	enter, space := el.Shortcut(0, ui.KeyEnter), el.Shortcut(0, ui.KeySpace)
	switch clicked := memory.turn.clicked(el); {
	case enter || space:
		open(memory.selected)
	case clicked && over:
		open(hovered)
	case clicked:
		// Pressed by assistive technology, which points at nothing.
		open(memory.selected)
	}

	a.lit = hovered
	if el.FocusVisible() || el.Focused() && memory.byKeys {
		a.ring = memory.selected
		if a.lit == "" || memory.byKeys {
			a.lit = memory.selected
		}
	}
	a.lineage = a.lineageOf(a.lit)
	theme := k.Theme()
	a.looks = make(map[string]look, len(s.Map.Nodes))
	for _, n := range s.Map.Nodes {
		a.looks[n.ID] = look{
			grow: el.AnimateTo("grow "+n.ID, kit.Flag(n.ID == a.lit), theme.Motion.FastSpatial.Anim()),
			fade: el.AnimateTo("fade "+n.ID, kit.Flag(a.lit != "" && !a.lineage[n.ID]), theme.Motion.DefaultEffects.Anim()),
		}
	}

	label := s.Description
	if node, ok := a.nodes[memory.selected]; ok && s.Describe != nil && el.Focused() {
		label += ", " + s.Describe(node)
	}
	el.Label(label)
	colours := *k.Colors()
	present(k, el, s.Description, func() { open(memory.selected) }, func(p *ui.Painter, r ui.Rect) { a.draw(p, r, &colours) })
	return el
}

// lineageOf are the node with id, the nodes that it uses and those that use it.
func (a *atlas) lineageOf(id string) map[string]bool {
	if id == "" {
		return nil
	}
	lineage := map[string]bool{id: true}
	for _, down := range []bool{true, false} {
		reached := map[string]bool{id: true}
		// The links join planes that are next to each other, and there are three
		// of them, so two steps reach all.
		for range 2 {
			for _, link := range a.spec.Map.Links {
				from, to := link.From, link.To
				if !down {
					from, to = to, from
				}
				if reached[from] {
					reached[to], lineage[to] = true, true
				}
			}
		}
	}
	return lineage
}

// move moves the node of the keyboard: left and right through the nodes of its
// plane from one side to the other, whatever row they stand in, and up and down
// to the nearest node of the next plane that has one. It reports whether an arrow
// was pressed.
func (a *atlas) move(el ui.Element, memory *atlasState) bool {
	left, right := el.Shortcut(0, ui.KeyLeft), el.Shortcut(0, ui.KeyRight)
	up, down := el.Shortcut(0, ui.KeyUp), el.Shortcut(0, ui.KeyDown)
	current, ok := a.nodes[memory.selected]
	if !ok {
		return false
	}
	// nearest selects the node of the plane that is nearest to the current one.
	nearest := func(layer scene.Layer) bool {
		best, distance := "", math.Inf(1)
		for _, n := range a.spec.Map.Nodes {
			if n.Layer != layer {
				continue
			}
			if away := math.Abs(n.X-current.X) + math.Abs(n.Z-current.Z)*0.1; away < distance {
				best, distance = n.ID, away
			}
		}
		if best != "" {
			memory.selected = best
		}
		return best != ""
	}
	switch {
	case left, right:
		plane := slices.DeleteFunc(slices.Clone(a.spec.Map.Nodes), func(n scene.Node) bool { return n.Layer != current.Layer })
		slices.SortStableFunc(plane, func(x, y scene.Node) int { return cmp.Or(cmp.Compare(x.X, y.X), cmp.Compare(x.Z, y.Z)) })
		i := slices.IndexFunc(plane, func(n scene.Node) bool { return n.ID == current.ID })
		if left && i > 0 {
			memory.selected = plane[i-1].ID
		} else if right && i < len(plane)-1 {
			memory.selected = plane[i+1].ID
		}
	case up:
		for layer := current.Layer - 1; layer >= scene.LayerProjects; layer-- {
			if nearest(layer) {
				break
			}
		}
	case down:
		for layer := current.Layer + 1; layer <= scene.LayerPlugins; layer++ {
			if nearest(layer) {
				break
			}
		}
	}
	return left || right || up || down
}

// view is the camera that fits the map into r, turned as the person turned it:
// as large as it fits as it starts, and smaller where it is turned so that more
// of it would not show.
func (a *atlas) view(r ui.Rect) camera {
	// fit is the scale that fits the map seen from yaw and pitch, and its middle.
	fit := func(yaw, pitch float64) (scale, u, v float64) {
		c := newCamera(yaw, pitch, 1)
		minU, maxU, minV, maxV := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
		for _, x := range []float64{-planeHalfW, planeHalfW} {
			for _, y := range []float64{-planeGap, planeGap + nodeRise} {
				for _, z := range []float64{-planeHalfD, planeHalfD} {
					u, v, _ := c.raw(x, y, z)
					minU, maxU = math.Min(minU, u), math.Max(maxU, u)
					minV, maxV = math.Min(minV, v), math.Max(maxV, v)
				}
			}
		}
		// Room for the nodes over the top plane and the names under the
		// bottom one.
		width, height := float64(r.W-24), float64(r.H-2*atlasMargin)
		return math.Max(1, math.Min(width/(maxU-minU), height/(maxV-minV))), (minU + maxU) / 2, (minV + maxV) / 2
	}
	yaw, pitch := float64(atlasYaw+a.yaw), float64(a.pitch)
	rest, _, _ := fit(atlasYaw, atlasPitch)
	scale, u, v := fit(yaw, pitch)
	scale = math.Min(rest, scale)
	cam := newCamera(yaw, pitch, float32(scale))
	cam.cx = r.X + r.W/2 - float32(u*scale)
	cam.cy = r.Y + r.H/2 - float32(v*scale)
	return cam
}

// place is where a node stands, in the window.
func place(cam camera, n scene.Node) point {
	return cam.at(n.X*nodeSpreadX, planeY(n.Layer)+nodeRise, n.Z*nodeSpreadZ)
}

func planeY(layer scene.Layer) float64 { return planeGap * float64(1-int(layer)) }

// labelRunes is how many characters of the name of each node fit between it and
// the next node of its plane that stands beside it: under a shape, or in the pill
// of a version.
func (a *atlas) labelRunes(cam camera) map[string]int {
	places := make([]point, len(a.spec.Map.Nodes))
	widths := make([]float32, len(a.spec.Map.Nodes))
	width := atlasRuneWidth * a.text
	// padding is what the pill of a version is wider than its name.
	padding := func(n scene.Node) float32 {
		if n.Kind == scene.KindVersion {
			return pillPadding
		}
		return 0
	}
	for i, n := range a.spec.Map.Nodes {
		places[i] = place(cam, n)
		widths[i] = float32(utf8.RuneCountInString(a.name(n)))*width + padding(n)
	}
	runes := make(map[string]int, len(places))
	for i, n := range a.spec.Map.Nodes {
		room := atlasLabelRunes*width + padding(n)
		for j, other := range a.spec.Map.Nodes {
			// Names on lines apart do not meet. Two names beside one another
			// share the room between them, and a short one leaves more of it.
			if i != j && other.Layer == n.Layer && math.Abs(float64(places[i].y-places[j].y)) < nodeSize*0.6 {
				apart := float32(math.Abs(float64(places[i].x - places[j].x)))
				room = min(room, max(apart, 2*apart-widths[j])-nameGap)
			}
		}
		runes[n.ID] = min(max(int((room-padding(n))/width), 5), atlasLabelRunes)
	}
	return runes
}

// nodeAt is the node whose shape or name (x, y) of the element is on, if one
// is: the nearest to the point for its size, and the one of the upper plane
// among those that are as near.
func (a *atlas) nodeAt(x, y float32, r ui.Rect) string {
	cam := a.view(r)
	runes := a.labelRunes(cam)
	found, nearest := "", float32(1)
	// within is how far (x, y) is from the middle of an ellipse, 1 at its edge.
	within := func(at point, halfW, halfH float32) float32 {
		dx, dy := (x-at.x)/halfW, (y-at.y)/halfH
		return dx*dx + dy*dy
	}
	for _, n := range a.spec.Map.Nodes {
		at := place(cam, n)
		width := float32(utf8.RuneCountInString(shorten(a.name(n), runes[n.ID]))) * atlasRuneWidth * a.text / 2
		distance := within(at, nodeSize*0.75, nodeSize*0.75)
		if n.Kind == scene.KindVersion {
			distance = within(at, max(width+10, nodeSize*0.7), nodeSize*0.55)
		} else {
			distance = min(distance, within(point{at.x, at.y + nodeSize*0.62 + 8*a.text}, max(width, 18), 10*a.text))
		}
		if distance < nearest {
			found, nearest = n.ID, distance
		}
	}
	return found
}

func (a *atlas) draw(p *ui.Painter, r ui.Rect, cs *kit.Palette) {
	cam := a.view(r)
	places := make(map[string]point, len(a.spec.Map.Nodes))
	installing := false
	for _, n := range a.spec.Map.Nodes {
		places[n.ID] = place(cam, n)
		installing = installing || n.State == scene.StateInstalling
	}
	phase := float32(0)
	if installing && !a.still {
		phase = float32(p.Now().UnixMilli()%1000) / 1000
	}
	runes := a.labelRunes(cam)
	p.Clip(r, kit.CornerExtraLarge, func() {
		p.Fill(r, cs.SurfaceContainerLow, 0)
		// From the bottom plane up: each plane, the links that rise from its
		// nodes to the plane over it, and its nodes over them.
		for layer := scene.LayerPlugins; layer >= scene.LayerProjects; layer-- {
			a.plane(p, cam, cs, r, layer)
			for _, link := range a.spec.Map.Links {
				from, fine := a.nodes[link.From]
				to, found := a.nodes[link.To]
				if fine && found && to.Layer == layer && from.Layer == layer-1 {
					a.link(p, cs, places[link.From], places[link.To], link, phase)
				}
			}
			// The farthest first, so that a node of a row in front covers one behind it.
			for _, n := range a.farthestFirst(cam, layer) {
				if n.ID != a.lit {
					a.node(p, cs, n, places[n.ID], runes[n.ID], phase)
				}
			}
		}
		// What is pointed at is over everything, with its whole name.
		if n, ok := a.nodes[a.lit]; ok {
			a.node(p, cs, n, places[n.ID], math.MaxInt, phase)
		}
	})
	if installing && !a.still {
		p.AnimationFrameRate(30)
	}
}

// farthestFirst are the nodes of the plane of layer, those farther from the
// viewer first.
func (a *atlas) farthestFirst(cam camera, layer scene.Layer) []scene.Node {
	plane := slices.DeleteFunc(slices.Clone(a.spec.Map.Nodes), func(n scene.Node) bool { return n.Layer != layer })
	depth := func(n scene.Node) float64 {
		return cam.depth(n.X*nodeSpreadX, planeY(n.Layer)+nodeRise, n.Z*nodeSpreadZ)
	}
	slices.SortStableFunc(plane, func(x, y scene.Node) int { return cmp.Compare(depth(y), depth(x)) })
	return plane
}

// plane draws the plane of a layer, with its name beside its leftmost corner
// where there is room for it.
func (a *atlas) plane(p *ui.Painter, cam camera, cs *kit.Palette, r ui.Rect, layer scene.Layer) {
	y := planeY(layer)
	corners := []point{
		cam.at(-planeHalfW, y, planeHalfD), cam.at(planeHalfW, y, planeHalfD),
		cam.at(planeHalfW, y, -planeHalfD), cam.at(-planeHalfW, y, -planeHalfD),
	}
	fill := [...]ui.Color{cs.PrimaryContainer.Alpha(0.4), cs.SurfaceContainerHighest.Alpha(0.55), cs.SecondaryContainer.Alpha(0.24)}[layer]
	// A rounded rectangle laid on the plane, rather than a path: the masks of
	// paths as large as the planes would grow the glyph atlas of the toolkit,
	// which keeps what it grew to (docs/en/dev/memory.md#motion-and-memory).
	cam.onFace(p, [3]float64{-planeHalfW, y, planeHalfD}, [3]float64{1, 0, 0}, [3]float64{0, 0, -1}, func() {
		rect := ui.Rect{W: 200 * planeHalfW, H: 200 * planeHalfD}
		p.Fill(rect, fill, 100*planeCorner)
		p.Stroke(rect, cs.OutlineVariant, 100*planeCorner, 100/cam.scale)
	})
	left := corners[0]
	for _, c := range corners[1:] {
		if c.x < left.x {
			left = c
		}
	}
	span := ui.Span{Text: a.spec.Planes[layer], Font: kit.UIFamilies, Size: atlasCaption * a.text, Weight: 700, Color: cs.OnSurfaceVariant}
	if w, h := p.MeasureText(0, span); left.x-w-10 >= r.X+8 {
		p.RichText(left.x-w-6, left.y-h/2, 0, span)
	}
}

func (a *atlas) link(p *ui.Painter, cs *kit.Palette, from, to point, link scene.Link, phase float32) {
	colour, width := cs.Outline.Alpha(0.5), float32(1.4)
	switch link.State {
	case scene.StateMissing:
		colour = cs.Error.Alpha(0.8)
	case scene.StateInstalling:
		colour, width = cs.Tertiary, 2
	}
	if a.lit != "" {
		if a.lineage[link.From] && a.lineage[link.To] {
			width = 2.8
			if link.State == scene.StateReady {
				colour = cs.Primary
			}
		} else {
			colour = colour.Alpha(1 - 0.7*max(a.looks[link.From].fade, a.looks[link.To].fade))
		}
	}
	middle := (to.y - from.y) / 2
	curve := [4]point{from, {from.x, from.y + middle}, {to.x, to.y - middle}, to}
	// Bars rather than a path, whose mask would cover the whole box of the curve:
	// those of the links grew the glyph atlas of a phone to 2048 × 2048.
	switch link.State {
	case scene.StateInstalling:
		// Moving from the plugin to the version, a stretch of 12 dp a second.
		marching(p, curve, phase*12, 7, 5, width, colour)
	case scene.StateMissing:
		marching(p, curve, 0, 5, 4, width, colour)
	default:
		// The colour as it shows over the ground, opaque.
		over := colour
		over.A = 255
		strand(p, curve, width, mix(cs.SurfaceContainerLow, over, float32(colour.A)/255))
	}
}

// name is the name of a node as the map writes it.
func (a *atlas) name(n scene.Node) string {
	if n.Kind == scene.KindGlobal {
		return a.spec.Global
	}
	return n.Label
}

// node draws a node: its shape, with its name under it, or for a version its
// pill.
func (a *atlas) node(p *ui.Painter, cs *kit.Palette, n scene.Node, at point, runes int, phase float32) {
	shown := a.looks[n.ID]
	size := nodeSize * (1 + 0.18*shown.grow)
	tint := func(c ui.Color) ui.Color { return c.Alpha(1 - 0.6*shown.fade) }
	switch n.Kind {
	case scene.KindGlobal:
		p.Shadow(square(at, size*0.9), size*0.45, 0, 2, 6, 0, tint(black.Alpha(0.16)))
		shapeAt(p, shapes.ShapeCookie9.Cubics, at.x, at.y, size*1.15, 0, tint(cs.Primary))
		icon(p, "globalScope", at.x, at.y, size*0.6, tint(cs.OnPrimary))
	case scene.KindProject:
		p.Shadow(square(at, size), size*0.3, 0, 2, 6, 0, tint(black.Alpha(0.16)))
		p.Fill(square(at, size), tint(cs.PrimaryContainer), size*0.3)
		icon(p, "projects", at.x, at.y, size*0.62, tint(cs.OnPrimaryContainer))
		if n.State == scene.StateMissing {
			badge := point{at.x + size*0.45, at.y - size*0.45}
			p.Fill(square(badge, 15), tint(cs.Error), 7.5)
			icon(p, "warning", badge.x, badge.y, 11, tint(cs.OnError))
		}
	case scene.KindVersion:
		a.version(p, cs, n, at, size, runes, tint, phase)
		return
	case scene.KindPlugin:
		background, foreground := kit.AvatarColors(cs, n.Sdk)
		if n.State == scene.StateMissing {
			background, foreground = cs.ErrorContainer, cs.OnErrorContainer
		}
		p.Shadow(square(at, size*0.8), size*0.4, 0, 2, 6, 0, tint(black.Alpha(0.14)))
		shapeAt(p, kit.DecorativeShape(n.Sdk).Cubics, at.x, at.y, size, 0, tint(background))
		label(p, kit.Initial(n.Sdk), at.x, at.y, size*0.42, 800, tint(foreground))
	}
	if a.ring == n.ID {
		p.Stroke(square(at, size*1.4), cs.Secondary, size*0.5, 3)
	}
	caption(p, cs, shorten(a.name(n), runes), at.x, at.y+size*0.62+8*a.text, atlasCaption*a.text, tint)
}

// square is the square of side dp centred at a point.
func square(at point, side float32) ui.Rect {
	return ui.Rect{X: at.x - side/2, Y: at.y - side/2, W: side, H: side}
}

// version is a pill with the name of a version.
func (a *atlas) version(p *ui.Painter, cs *kit.Palette, n scene.Node, at point, size float32, runes int, tint func(ui.Color) ui.Color, phase float32) {
	background, foreground := cs.SecondaryContainer, cs.OnSecondaryContainer
	switch n.State {
	case scene.StateMissing:
		background, foreground = cs.ErrorContainer, cs.OnErrorContainer
	case scene.StateInstalling:
		background, foreground = cs.TertiaryContainer, cs.OnTertiaryContainer
	}
	span := ui.Span{Text: shorten(n.Label, runes), Font: kit.UIFamilies, Size: atlasCaption * a.text * size / nodeSize, Weight: 700, Color: tint(foreground)}
	w, h := p.MeasureText(0, span)
	box := ui.Rect{X: at.x - (w+pillPadding)/2, Y: at.y - h/2 - 4, W: w + pillPadding, H: h + 8}
	p.Shadow(box, box.H/2, 0, 1, 4, 0, tint(black.Alpha(0.14)))
	p.Fill(box, tint(background), box.H/2)
	switch n.State {
	case scene.StateMissing:
		p.StrokeDashed(box, tint(cs.Error), box.H/2, 1.2)
	case scene.StateInstalling:
		// A spinner on a disc at the corner.
		corner := point{box.X + box.W - 2, box.Y + 2}
		p.Fill(square(corner, 16), tint(cs.Tertiary), 8)
		var spinner ui.Path
		spinner.Circle(corner.x, corner.y, 4.5)
		spinner.Dash(-phase*28.3, 19, 9.3)
		p.StrokePath(&spinner, 2, tint(cs.OnTertiary))
	}
	if a.ring == n.ID {
		p.Stroke(ui.Rect{X: box.X - 4, Y: box.Y - 4, W: box.W + 8, H: box.H + 8}, cs.Secondary, box.H/2+4, 3)
	}
	p.RichText(at.x-w/2, at.y-h/2, 0, span)
}

// caption is the name under a node, on a ground that keeps it readable over what
// is behind it.
func caption(p *ui.Painter, cs *kit.Palette, text string, x, y, size float32, tint func(ui.Color) ui.Color) {
	span := ui.Span{Text: text, Font: kit.UIFamilies, Size: size, Weight: 600, Color: tint(cs.OnSurface)}
	w, h := p.MeasureText(0, span)
	p.Fill(ui.Rect{X: x - w/2 - 4, Y: y - h/2, W: w + 8, H: h}, tint(cs.Surface.Alpha(0.8)), h/2)
	p.RichText(x-w/2, y-h/2, 0, span)
}

// shorten cuts text to runes characters, with an ellipsis.
func shorten(text string, runes int) string {
	if utf8.RuneCountInString(text) <= runes {
		return text
	}
	cut := []rune(text)[:max(runes-1, 1)]
	return strings.TrimRight(string(cut), "-+._ ") + "…"
}
