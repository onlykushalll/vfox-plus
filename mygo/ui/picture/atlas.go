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

// The map of an environment as a landscape: the plugins are springs at the back,
// the versions that are used pools on the way, and the projects and the global
// versions islands at the front, joined by the rivers of river.go. A missing
// version is a dry bed, and a version that installs fills its bed as far as it
// has come. The water flows in as the map appears and while the pointer or the
// keyboard is on it; otherwise it rests, as everything on an idle page does. The
// map turns when it is dragged, keeps turning for a moment when it is let go,
// lights what a node is linked to while the pointer or the keyboard is on it, and
// opens what is pressed. The arrows of the keyboard move between the nodes, and
// Enter opens one. A crowded map merges its versions into its plugins (see
// crowd.go).

import (
	"cmp"
	"math"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"github.com/version-fox/vfox-plus/mygo/core/scene"
	"github.com/version-fox/vfox-plus/mygo/ui/kit"
	"github.com/version-fox/vfox-plus/mygo/ui/shapes"
)

const (
	// The land is half as wide and half as deep as this, narrower in a narrow
	// window.
	landHalfW   = 3.8
	landNarrowW = 2.75
	landHalfD   = 2.75
	// The nodes stay within this share of the land across, and the rows of a band
	// stand apart by bandRows times their Z; wander moves each node a little off
	// its band, so that the land does not look ruled.
	nodeSpread = 0.8
	bandRows   = 0.72
	wander     = 0.12
	// nodeSize is the width of a node in dp, and atlasMargin the room over and
	// under the land.
	nodeSize    = 30
	atlasMargin = 16

	// The map starts facing straight on.
	atlasYaw   = 0
	atlasPitch = 0.62
	// How far the view turns each way from where it starts, and how low and high
	// it is seen from; a narrow window looks down more, as it is taller than wide.
	atlasYawRange  = 0.9
	atlasPitchLow  = 0.36
	atlasPitchHigh = 1.08
	narrowPitch    = 0.14
	// atlasCaption is the size of a name, and atlasRuneWidth the width of a
	// character of it, before the text of the interface scales them.
	atlasCaption    = 11
	atlasRuneWidth  = 6.4
	atlasLabelRunes = 16
	// The names and the pills have the weight of the labels of the type scale of
	// the interface, and the initials of the plugins are set as those of its
	// avatars: every other size and weight is a font of its own, whose metrics
	// and glyphs stay in memory (docs/en/dev/memory.md#motion-and-memory).
	captionWeight = 500
	pillWeight    = 500
	initialWeight = 700
	// pillPadding is the room of a pill of a version beyond its text, and
	// nameGap the room between two names.
	pillPadding = 18
	nameGap     = 2

	// arrival is how long the water takes to flow in once the map appears, and
	// lingering how long it flows on afterwards.
	arrival   = 1400 * time.Millisecond
	lingering = 6 * time.Second
	// flowRate is how many frames a second the map draws while its water flows.
	flowRate = 24
)

var (
	// bandZ is how far back the band of each layer lies.
	bandZ = [...]float64{scene.LayerProjects: -1.72, scene.LayerVersions: -0.05, scene.LayerPlugins: 1.72}
	// nodeRise is how far over the ground the nodes of a kind stand.
	nodeRise = map[scene.NodeKind]float64{
		scene.KindGlobal: 0.36, scene.KindProject: 0.34, scene.KindVersion: 0.18, scene.KindPlugin: 0.42,
	}
)

// AtlasSpec describes a map.
type AtlasSpec struct {
	// ID identifies the picture among its siblings between builds.
	ID string
	// Map is what the picture shows.
	Map scene.Map
	// Bands name the bands from the front: projects, versions and plugins.
	Bands [3]string
	// Global names the node of the versions that new shells use.
	Global string
	// Description names the picture for assistive technology, and Describe a
	// node of it.
	Description string
	Describe    func(scene.Node) string
	// OnOpen opens what a node stands for.
	OnOpen func(scene.Node)
	// Height is the height of the picture in dp; 380 by default, and 320 where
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
	// lifted is where a pointer that pressed the map let it go, until a build
	// takes the click of it; nil otherwise.
	lifted *ui.Point
	// born is when the map was first drawn, flow how far its water has flowed, in
	// seconds, and flowed when it last moved on.
	born   time.Time
	flow   float64
	flowed time.Time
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
	// narrow is whether the window is narrow.
	narrow bool
	// lit is the node that is pointed at, or that the keyboard is on, and
	// lineage the nodes that it is linked to.
	lit     string
	lineage map[string]bool
	// ring is the node that has the ring of the keyboard focus.
	ring string
	// watched is whether the pointer or the keyboard is on the map.
	watched bool
	still   bool
	// text scales the text of the picture.
	text float32
	// reveal is how far the water has flowed in as the map appeared, from 0 to 1,
	// flow how far it has flowed since, and flowing whether it moves.
	reveal  float32
	flow    float64
	flowing bool
	// calm is whether the water moves only as the map appears and where an
	// installation fills its bed.
	calm   bool
	memory *atlasState
	// crowd is where the nodes of a crowded map stand; nil for a map that is not.
	crowd *arrangement
	// painting is told each frame that the map asks to be painted again
	// (kit.Env.PaintsAgain).
	painting func()
}

// Atlas is the map of an environment.
func Atlas(k kit.Ctx, s AtlasSpec) ui.Element {
	k.Key(s.ID)
	el := canvas(k).FillWidth().Cursor(ui.CursorGrab).Focusable().FocusRing(false)
	memory := ui.Local(el, "atlas", func() atlasState { return atlasState{turn: turn{pitch: atlasPitch}} })
	width, _ := k.Size()
	narrow := width < narrowPicture
	// The picture is as wide as it was drawn last, or, the first time, as the
	// window without the room around it.
	wide := el.LayoutBounds().W
	if wide <= 0 {
		wide = width - 32
	}
	crowd := s.crowd(narrow, wide, textScale(k))
	height := s.Height
	switch {
	case height != 0:
	case crowd != nil:
		height = crowd.height
	case narrow:
		height = 320
	default:
		height = 380
	}
	el.Height(height)
	a := &atlas{
		spec: s, nodes: make(map[string]scene.Node, len(s.Map.Nodes)), narrow: narrow, crowd: crowd,
		still: k.Theme().Still(k.Preferences().ReduceMotion), text: textScale(k), memory: memory, painting: k.Env.PaintsAgain,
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
	box := el.LayoutBounds()
	under := func(x, y float32) string { return a.nodeAt(x, y, ui.Rect{W: box.W, H: box.H}) }
	x, y, over := el.PointerPosition()
	hovered := ""
	if over {
		hovered = under(x, y)
		if hovered != "" && !el.Pressed() {
			el.Cursor(ui.CursorPointer)
		}
	}
	// A click opens the node where the pointer let go, which the release says as
	// it comes: the pointer of a finger leaves as it lifts, before the build that
	// sees the click, and that build finds no pointer over the map.
	el.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind == ui.InputPointerUp && ev.Button == 0 && !ev.Canceled {
			memory.lifted = &ui.Point{X: ev.X, Y: ev.Y}
		}
	})
	enter, space := el.Shortcut(0, ui.KeyEnter), el.Shortcut(0, ui.KeySpace)
	switch clicked := memory.turn.clicked(el); {
	case enter || space:
		open(memory.selected)
	case clicked && memory.lifted != nil:
		open(under(memory.lifted.X, memory.lifted.Y))
	case clicked:
		// Pressed by assistive technology, which points at nothing.
		open(memory.selected)
	}
	if !el.Pressed() {
		// Its click, if it had one, is taken.
		memory.lifted = nil
	}

	a.lit = hovered
	keys := el.FocusVisible() || el.Focused() && memory.byKeys
	if keys {
		a.ring = memory.selected
		if a.lit == "" || memory.byKeys {
			a.lit = memory.selected
		}
	}
	a.watched = over || keys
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

// crowd merges the versions of a crowded map into its plugins and places its
// nodes in a picture wide dp wide (see crowd.go); it answers nil for a map that is
// not crowded, which stays as it is.
func (s *AtlasSpec) crowd(narrow bool, wide, text float32) *arrangement {
	if !s.Map.Crowded(narrow) {
		return nil
	}
	s.Map = s.Map.Merged()
	return arrange(s.Map, wide, narrow, text)
}

// lineageOf are the node with id, the nodes that it uses and those that use it.
func (a *atlas) lineageOf(id string) map[string]bool {
	if id == "" {
		return nil
	}
	lineage := map[string]bool{id: true}
	for _, down := range []bool{true, false} {
		reached := map[string]bool{id: true}
		// The links join bands that are next to each other, and there are three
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
// band from one side to the other, whatever row they stand in, and up (towards the
// springs, at the back) and down (towards the front) to the nearest node of the
// next band that has one. It reports whether an arrow was pressed.
func (a *atlas) move(el ui.Element, memory *atlasState) bool {
	left, right := el.Shortcut(0, ui.KeyLeft), el.Shortcut(0, ui.KeyRight)
	up, down := el.Shortcut(0, ui.KeyUp), el.Shortcut(0, ui.KeyDown)
	current, ok := a.nodes[memory.selected]
	if !ok {
		return false
	}
	if a.crowd != nil {
		if left || right || up || down {
			a.walk(left, right, up, down, current, memory)
		}
		return left || right || up || down
	}
	// nearest selects the node of the band that is nearest to the current one.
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
		band := slices.DeleteFunc(slices.Clone(a.spec.Map.Nodes), func(n scene.Node) bool { return n.Layer != current.Layer })
		slices.SortStableFunc(band, func(x, y scene.Node) int { return cmp.Or(cmp.Compare(x.X, y.X), cmp.Compare(x.Z, y.Z)) })
		i := slices.IndexFunc(band, func(n scene.Node) bool { return n.ID == current.ID })
		if left && i > 0 {
			memory.selected = band[i-1].ID
		} else if right && i < len(band)-1 {
			memory.selected = band[i+1].ID
		}
	case up:
		for layer := current.Layer + 1; layer <= scene.LayerPlugins; layer++ {
			if nearest(layer) {
				break
			}
		}
	case down:
		for layer := current.Layer - 1; layer >= scene.LayerProjects; layer-- {
			if nearest(layer) {
				break
			}
		}
	}
	return left || right || up || down
}

// halfWidth is half the width of the land of the map.
func (a *atlas) halfWidth() float64 {
	if a.narrow {
		return landNarrowW
	}
	return landHalfW
}

// foot is where a node stands on the ground.
func (a *atlas) foot(n scene.Node) ground {
	if a.crowd != nil {
		return a.crowd.feet[n.ID]
	}
	off := float64(int(kit.StableHash(n.ID)%21)-10) / 10 * wander
	return ground{n.X * a.halfWidth() * nodeSpread, bandZ[n.Layer] + n.Z*bandRows + off}
}

// view is the camera that fits the map into r, turned as the person turned it:
// as large as it fits as it starts, and smaller where it is turned so that more
// of it would not show.
func (a *atlas) view(r ui.Rect) camera {
	half := a.halfWidth()
	start := atlasPitch
	if a.narrow {
		start += narrowPitch
	}
	// fit is the scale that fits the map seen from yaw and pitch, and its middle.
	fit := func(yaw, pitch float64) (scale, u, v float64) {
		c := newCamera(yaw, pitch, 1)
		minU, maxU, minV, maxV := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
		take := func(x, y, z float64) {
			u, v, _ := c.raw(x, y, z)
			minU, maxU = math.Min(minU, u), math.Max(maxU, u)
			minV, maxV = math.Min(minV, v), math.Max(maxV, v)
		}
		depth := a.halfDepth()
		// The sides of the land of a crowded map, which is deep, are straight and
		// would be cut where they passed the picture, unlike its corners.
		side := 0.96
		if a.crowd != nil {
			side = 1
		}
		for _, x := range []float64{-half, half} {
			for _, z := range []float64{-depth, depth} {
				take(x*side, 0, z*0.96)
			}
			// The springs stand over the back of the land.
			if a.crowd != nil {
				take(x*nodeSpread, 0.55, a.crowd.back+0.2)
			} else {
				take(x*nodeSpread, 0.85, bandZ[scene.LayerPlugins]+bandRows)
			}
		}
		width, height := float64(r.W-16), float64(r.H-2*atlasMargin)
		return math.Max(1, math.Min(width/(maxU-minU), height/(maxV-minV))), (minU + maxU) / 2, (minV + maxV) / 2
	}
	yaw := float64(atlasYaw + a.yaw)
	pitch := float64(a.pitch)
	if a.narrow {
		pitch += narrowPitch
	}
	rest, _, _ := fit(atlasYaw, start)
	scale, u, v := fit(yaw, pitch)
	scale = math.Min(rest, scale)
	cam := newCamera(yaw, pitch, float32(scale))
	cam.cx = r.X + r.W/2 - float32(u*scale)
	cam.cy = r.Y + r.H/2 - float32(v*scale)
	return cam
}

// place is where a node shows, in the window.
func (a *atlas) place(cam camera, n scene.Node) point {
	at := a.foot(n)
	return cam.at(at.x, a.rise(n), at.z)
}

// labelRunes is how many characters of the name of each node fit between it and
// the next node of its band that stands beside it: under a shape, or in the pill
// of a version.
func (a *atlas) labelRunes(cam camera) map[string]int {
	places := make([]point, len(a.spec.Map.Nodes))
	widths := make([]float32, len(a.spec.Map.Nodes))
	width := atlasRuneWidth * a.text
	// padding is what the pill of a version is wider than its name; a plugin of a
	// crowded map has one under its name.
	padding := func(n scene.Node) float32 {
		if n.Kind == scene.KindVersion || a.crowd != nil && n.Kind == scene.KindPlugin {
			return pillPadding
		}
		return 0
	}
	for i, n := range a.spec.Map.Nodes {
		places[i] = a.place(cam, n)
		long := utf8.RuneCountInString(a.name(n))
		if a.crowd != nil && n.Kind == scene.KindPlugin {
			long = max(long, utf8.RuneCountInString(toolVersion(n, atlasLabelRunes)))
		}
		widths[i] = float32(long)*width + padding(n)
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
// is: the nearest to the point for its size, and the one farther forward among
// those that are as near.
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
		at := a.place(cam, n)
		width := float32(utf8.RuneCountInString(shorten(a.name(n), runes[n.ID]))) * atlasRuneWidth * a.text / 2
		distance := within(at, nodeSize*0.75, nodeSize*0.75)
		switch {
		case a.crowd != nil && n.Kind == scene.KindPlugin:
			// The name and the pill under the shape are as much the node.
			pill := float32(utf8.RuneCountInString(toolVersion(n, runes[n.ID]))) * atlasRuneWidth * a.text / 2
			name, version := a.nameAt(at), a.pillAt(at)
			distance = within(at, crowdSize*0.7, crowdSize*0.7)
			distance = min(distance, within(point{at.x, (name.y + version.y) / 2}, max(width, pill+9, 18), 18*a.text))
		case n.Kind == scene.KindVersion:
			distance = within(at, max(width+10, nodeSize*0.7), nodeSize*0.55)
		default:
			distance = min(distance, within(point{at.x, at.y + nodeSize*0.62 + 8*a.text}, max(width, 18), 10*a.text))
		}
		if distance < nearest {
			found, nearest = n.ID, distance
		}
	}
	return found
}

// tick moves the water on while the map is watched, installs or has just
// appeared, and asks for the next frame as long as it moves. On a crowded map
// only the rivers of what is lit have a current, which a calm one keeps still.
func (a *atlas) tick(p *ui.Painter, installing bool) {
	m := a.memory
	a.reveal, a.flowing = 1, false
	if m == nil {
		return
	}
	now := p.Now()
	if m.born.IsZero() {
		m.born = now
	}
	age := now.Sub(m.born)
	if !a.still {
		a.reveal = float32(min(max(age.Seconds()/arrival.Seconds(), 0), 1))
		current := a.watched || age < arrival+lingering
		if a.crowd != nil {
			current = a.lit != "" && !a.calm
		}
		a.flowing = installing || age < arrival || current
	}
	if a.flowing {
		if !m.flowed.IsZero() {
			m.flow += min(max(now.Sub(m.flowed).Seconds(), 0), 0.1)
		}
		m.flowed = now
		p.AnimationFrameRate(flowRate)
		a.painting()
	} else {
		m.flowed = time.Time{}
	}
	a.flow = m.flow
}

// drift is how far the strokes of the current and the dashes of the beds that
// fill have moved. Those of a calm map stay where they are, so that a frame of an
// installation draws little more than its front.
func (a *atlas) drift() float64 {
	if a.calm {
		return 0
	}
	return a.flow
}

func (a *atlas) draw(p *ui.Painter, r ui.Rect, cs *kit.Palette) {
	cam := a.view(r)
	installing := slices.ContainsFunc(a.spec.Map.Nodes, func(n scene.Node) bool { return n.State == scene.StateInstalling })
	// On the processor of a computer, as on Linux, a frame of the whole flow of a
	// crowded map can take longer than the time between two frames
	// (docs/en/dev/memory.md#motion-and-memory).
	a.calm = a.crowd != nil && !maskless(p)
	a.tick(p, installing)
	land := mix(cs.SurfaceContainerLow, cs.PrimaryContainer, 0.24)
	runes := a.labelRunes(cam)
	order := a.farthestFirst(cam)
	p.Clip(r, kit.CornerExtraLarge, func() {
		p.Fill(r, cs.SurfaceContainerLow, 0)
		a.land(p, cam, cs, r, land)
		a.rivers(p, cam, cs, land)
		for _, n := range order {
			a.shore(p, cam, cs, land, n)
		}
		// The farthest first, so that a node in front covers one behind it.
		for _, n := range order {
			if n.ID != a.lit {
				a.node(p, cs, n, a.place(cam, n), runes[n.ID])
			}
		}
		// What is pointed at is over everything, with its whole name.
		if n, ok := a.nodes[a.lit]; ok {
			a.node(p, cs, n, a.place(cam, n), math.MaxInt)
		}
	})
}

// farthestFirst are the nodes, those farther from the viewer first.
func (a *atlas) farthestFirst(cam camera) []scene.Node {
	nodes := slices.Clone(a.spec.Map.Nodes)
	depth := func(n scene.Node) float64 {
		at := a.foot(n)
		return cam.depth(at.x, 0, at.z)
	}
	slices.SortStableFunc(nodes, func(x, y scene.Node) int { return cmp.Compare(depth(y), depth(x)) })
	return nodes
}

// land draws the land, with the contour lines of a map, which rise towards the
// back, and the names of the bands beside it where there is room.
func (a *atlas) land(p *ui.Painter, cam camera, cs *kit.Palette, r ui.Rect, colour ui.Color) {
	half := a.halfWidth()
	// The land and its contours, which rise towards the back, where the springs
	// are. As the map starts, they are upright rounded rectangles, which cost
	// little to draw; turned, the same shapes on the ground, filled in rows and
	// outlined in bars.
	turned := math.Abs(cam.sinY) > 0.005
	for i, ring := range []struct{ z, w, d float64 }{{0, 1, 1}, {0.14, 0.9, 0.86}, {0.42, 0.72, 0.62}} {
		edge := mix(colour, cs.OutlineVariant, 0.45)
		if i == 0 {
			edge = mix(colour, cs.OutlineVariant, 0.8)
		}
		w, d := half*ring.w, a.halfDepth()*ring.d
		// The corners, round as the view starts: rx across and rz deep.
		rx := 0.92 * math.Min(w, d*cam.sinP)
		rz := rx / cam.sinP
		if turned {
			pts := cam.shore(ring.z, w, d, rx, rz)
			if i == 0 {
				fillConvex(p, pts, colour)
			}
			for k, from := range pts {
				segment(p, from, pts[(k+1)%len(pts)], 1, edge)
			}
			continue
		}
		corner, far := cam.at(-w, 0, ring.z+d), cam.at(w, 0, ring.z-d)
		rect := ui.Rect{X: corner.x, Y: corner.y, W: far.x - corner.x, H: far.y - corner.y}
		radius := float32(rx) * cam.scale
		if i == 0 {
			p.Fill(rect, colour, radius)
		}
		p.Stroke(rect, edge, radius, 1)
	}
	for layer, text := range a.spec.Bands {
		z := bandZ[layer]
		if a.crowd != nil {
			middle, there := a.crowd.bands[scene.Layer(layer)]
			if !there {
				continue
			}
			z = middle
		}
		at := cam.at(-half, 0, z)
		span := ui.Span{Text: text, Font: kit.UIFamilies, Size: atlasCaption * a.text, Weight: 700, Color: cs.OnSurfaceVariant}
		if w, h := p.MeasureText(0, span); at.x-w-10 >= r.X+8 {
			p.RichText(at.x-w-8, at.y-h/2, 0, span)
		}
	}
}

// stream is a river of the map as it is drawn.
type stream struct {
	water water
	hues  hues
	link  scene.Link
	// front is how far the water has come, and related whether it joins nodes of
	// the lineage of the lit one.
	front   float32
	related bool
	// quiet is a river of a crowded map that rests: narrow, pale and with no
	// current, until what it joins is pointed at.
	quiet bool
	seed  float64
}

// rivers draws the rivers of the links, from the node that a link names last, its
// source, to the one it names first. Those of the lineage of the lit node are
// over the others.
func (a *atlas) rivers(p *ui.Painter, cam camera, cs *kit.Palette, land ui.Color) {
	streams := a.streams(cam, cs, land)
	slices.SortStableFunc(streams, func(x, y stream) int { return cmp.Compare(kit.Flag(x.related), kit.Flag(y.related)) })
	// The others, then the lineage: in each, the rims and the beds, the water
	// over them, which merges where rivers meet, and the current.
	split := slices.IndexFunc(streams, func(s stream) bool { return s.related })
	if split < 0 {
		split = len(streams)
	}
	for _, group := range [][]stream{streams[:split], streams[split:]} {
		for i := range group {
			a.bed(p, cs, land, &group[i])
		}
		for i := range group {
			a.fill(p, cs, land, &group[i])
		}
		for i := range group {
			a.ripples(p, cs, &group[i])
		}
	}
}

// streams are the rivers of the links, as the camera sees them.
func (a *atlas) streams(cam camera, cs *kit.Palette, land ui.Color) []stream {
	// How many rivers run into each node and out of it, and which one each is.
	into, out := map[string][]int{}, map[string][]int{}
	links := a.spec.Map.Links
	for i, link := range links {
		into[link.From] = append(into[link.From], i)
		out[link.To] = append(out[link.To], i)
	}
	// spread keeps the rivers of a node apart where they meet it.
	spread := func(list []int, i int, step float64) float64 {
		return (float64(slices.Index(list, i)) - float64(len(list)-1)/2) * step / max(1, float64(len(list))/3)
	}
	var streams []stream
	for i, link := range links {
		mouth, fine := a.nodes[link.From]
		source, found := a.nodes[link.To]
		if !fine || !found {
			continue
		}
		version := mouth
		if source.Kind == scene.KindVersion {
			version = source
		}
		from, to := a.foot(source), a.foot(mouth)
		from.x += spread(out[link.To], i, 0.14)
		from.z -= 0.08
		to.x += spread(into[link.From], i, 0.18)
		to.z += 0.1
		seed := float64(kit.StableHash(link.From+" "+link.To)%1000) / 100
		meander := 0.24 * math.Sin(seed*2.3)
		if a.crowd != nil {
			meander /= 2
		}
		course := channel{
			course: [4]ground{from, {from.x + meander, from.z + (to.z-from.z)*0.5}, {to.x - meander, from.z + (to.z-from.z)*0.55}, to},
			seed:   seed,
		}
		users := float64(min(len(out[link.To]), 4))
		switch {
		case a.crowd != nil:
			// Many rivers are narrow, so that the ground shows between them.
			course.from, course.to = 0.07+0.015*users, 0.07
		case mouth.Kind == scene.KindVersion:
			course.from, course.to = 0.34, 0.25
		default:
			course.from, course.to = 0.13+0.035*users, 0.12
		}
		s := stream{water: course.see(cam), hues: riverHues(cs, land, version.Sdk), link: link, seed: seed}
		// The rivers flow in from the springs as the map appears.
		start := float32(0)
		if a.crowd == nil && mouth.Kind != scene.KindVersion {
			start = 0.35
		}
		s.front = min(max((a.reveal-start)/0.6, 0), 1)
		if link.State == scene.StateInstalling {
			// The water of an installation comes into its version from the
			// plugin, and goes on to those who use it once it is there.
			// On a crowded map the rivers of an installation come from its plugin.
			installed := mouth
			if a.crowd != nil {
				installed = source
			}
			progress := float32(0)
			if (a.crowd != nil || installed.Kind == scene.KindVersion) && installed.Progress != nil {
				progress = float32(*installed.Progress)
			}
			s.front = min(s.front, progress)
		}
		if a.lit != "" {
			s.related = a.lineage[link.From] && a.lineage[link.To]
			fade := max(a.looks[link.From].fade, a.looks[link.To].fade)
			if s.related {
				s.hues.rim = mix(land, cs.Primary, 0.75)
			} else {
				s.hues = s.hues.toward(land, 0.72*fade)
			}
		}
		if a.crowd != nil && !s.related && link.State == scene.StateReady {
			s.quiet = true
			s.hues = s.hues.toward(land, 0.5)
		}
		streams = append(streams, s)
	}
	return streams
}

// faded is a colour of a river that is not of the lineage of the lit node, faded
// toward the ground as its nodes are.
func (a *atlas) faded(land ui.Color, s *stream, col ui.Color) ui.Color {
	if a.lit == "" || s.related {
		return col
	}
	return mix(col, land, 0.72*max(a.looks[s.link.From].fade, a.looks[s.link.To].fade))
}

// bed draws what lies under the water of a river: its rim, or the dry bed of a
// version that is missing, or the bed that an installation fills.
func (a *atlas) bed(p *ui.Painter, cs *kit.Palette, land ui.Color, s *stream) {
	switch s.link.State {
	case scene.StateMissing:
		dry := a.faded(land, s, mix(land, cs.Error, 0.1))
		s.water.ribbon(p, 1, 0, func(float32) ui.Color { return dry })
		edge := a.faded(land, s, mix(land, cs.Error, 0.75))
		s.water.banks(p, 0, 1, 0, 5, 4, 1.3, edge)
		s.water.cracks(p, a.faded(land, s, mix(land, cs.Error, 0.45)))
	case scene.StateInstalling:
		coming := a.faded(land, s, mix(land, cs.Tertiary, 0.14))
		s.water.ribbon(p, 1, 0, func(float32) ui.Color { return coming })
		s.water.banks(p, s.front, 1, float32(a.drift()*14), 3, 5, 1.1, a.faded(land, s, mix(land, cs.Tertiary, 0.75)))
		s.water.ribbon(p, s.front, 1.6, func(float32) ui.Color { return a.faded(land, s, mix(land, cs.Tertiary, 0.55)) })
	default:
		// A river that rests has no rim, which halves what it takes to draw.
		if !s.quiet {
			rim := s.hues.rim
			s.water.ribbon(p, s.front, 1.6, func(t float32) ui.Color { return mix(land, rim, 0.55+0.45*t) })
		}
	}
}

// fill draws the water of a river, which deepens on its way.
func (a *atlas) fill(p *ui.Painter, cs *kit.Palette, land ui.Color, s *stream) {
	var colour ui.Color
	switch s.link.State {
	case scene.StateMissing:
		return
	case scene.StateInstalling:
		colour = a.faded(land, s, mix(land, cs.Tertiary, 0.34))
	default:
		colour = s.hues.water
	}
	paint := func(t float32) ui.Color { return mix(land, colour, 0.65+0.35*t) }
	if s.quiet {
		s.water.strand(p, s.front, paint)
		return
	}
	s.water.ribbon(p, s.front, 0, paint)
}

// ripples draws the current of a river, and the front of the water of an
// installation.
func (a *atlas) ripples(p *ui.Painter, cs *kit.Palette, s *stream) {
	if s.link.State == scene.StateMissing || s.front <= 0 || s.quiet {
		return
	}
	light, deep := s.hues.light, s.hues.deep
	if s.link.State == scene.StateInstalling {
		land := mix(cs.SurfaceContainerLow, cs.PrimaryContainer, 0.24)
		light, deep = mix(land, cs.Surface, 0.7), a.faded(land, s, cs.Tertiary)
	}
	s.water.current(p, a.drift(), s.front, s.seed, light, deep)
	if s.link.State == scene.StateInstalling && s.front < 1 {
		s.water.wavefront(p, s.front, a.flow, a.faded(mix(cs.SurfaceContainerLow, cs.PrimaryContainer, 0.24), s, cs.Tertiary))
	}
}

// shore draws the ground around a node: the pool of a spring or of a version, the
// island of a project and the planted island of the global versions.
func (a *atlas) shore(p *ui.Painter, cam camera, cs *kit.Palette, land ui.Color, n scene.Node) {
	s := a.appear(n)
	if s <= 0 {
		return
	}
	shown := a.looks[n.ID]
	tint := func(c ui.Color) ui.Color { return mix(c, land, 0.65*shown.fade) }
	at := a.foot(n)
	size := float64(s)
	switch n.Kind {
	case scene.KindPlugin:
		h := riverHues(cs, land, n.Sdk)
		water := mix(h.water, h.rim, 0.25)
		switch n.State {
		case scene.StateMissing:
			water = mix(land, cs.Error, 0.18)
		case scene.StateInstalling:
			water = mix(land, cs.Tertiary, 0.3)
		}
		if a.crowd != nil {
			cam.pool(p, at.x, at.z-0.02, 0.34*size, 0.22*size, tint(water))
			return
		}
		cam.pool(p, at.x, at.z-0.03, 0.5*size, 0.32*size, tint(water))
		a.reeds(p, cam, tint(mix(land, cs.Tertiary, 0.75)), ground{at.x - 0.46, at.z}, n.ID)
	case scene.KindVersion:
		water := mix(riverHues(cs, land, n.Sdk).water, land, 0.05)
		switch n.State {
		case scene.StateMissing:
			water = mix(land, cs.Error, 0.2)
		case scene.StateInstalling:
			water = mix(land, cs.Tertiary, 0.3)
		}
		cam.pool(p, at.x, at.z, 0.55*size, 0.36*size, tint(water))
	case scene.KindProject:
		if a.crowd != nil {
			size *= 0.82
		}
		cam.pool(p, at.x, at.z-0.02, 0.62*size, 0.42*size, tint(mix(land, cs.PrimaryContainer, 0.85)))
		cam.pool(p, at.x, at.z-0.02, 0.5*size, 0.32*size, tint(mix(land, cs.OutlineVariant, 0.6)))
	case scene.KindGlobal:
		if a.crowd != nil {
			cam.pool(p, at.x, at.z-0.02, 0.56*size, 0.38*size, tint(mix(land, cs.Primary, 0.4)))
			cam.pool(p, at.x, at.z-0.01, 0.46*size, 0.3*size, tint(cs.SurfaceContainerHighest))
			return
		}
		// A planter in the middle of the water, with what grows in it.
		cam.pool(p, at.x, at.z-0.04, 0.98*size, 0.62*size, tint(mix(land, cs.Primary, 0.28)))
		cam.pool(p, at.x, at.z-0.02, 0.84*size, 0.52*size, tint(mix(land, cs.Primary, 0.55)))
		cam.pool(p, at.x, at.z, 0.76*size, 0.46*size, tint(cs.SurfaceContainerHighest))
		for _, tree := range []struct {
			x, y, z float64
			size    float32
			cubics  []shapes.Cubic
			colour  ui.Color
		}{
			{-0.6, 0.16, 0.12, 0.62, shapes.ShapeSunny.Cubics, cs.TertiaryContainer},
			{0.62, 0.14, 0.1, 0.52, shapes.ShapeClover4.Cubics, cs.Tertiary},
		} {
			c := cam.at(at.x+tree.x, tree.y, at.z+tree.z)
			scaled(p, c, s, func() { shapeAt(p, tree.cubics, c.x, c.y, nodeSize*tree.size, 0, tint(tree.colour)) })
		}
		a.reeds(p, cam, tint(mix(land, cs.Tertiary, 0.75)), ground{at.x + 0.7, at.z - 0.18}, n.ID)
	}
}

// reeds draws the reeds at a place, which sway as the water flows.
func (a *atlas) reeds(p *ui.Painter, cam camera, colour ui.Color, at ground, seed string) {
	h := float64(kit.StableHash(seed) % 17)
	base := cam.at(at.x, 0, at.z)
	for i := range 5 {
		x := float64(i-2) * 0.055
		sway := math.Sin(a.flow*1.4+float64(i)+h) * 0.025
		top := cam.at(at.x+x*1.7+sway, 0.2+0.05*math.Mod(h+float64(i)*3, 4), at.z)
		bar(p, point{base.x + float32(x)*cam.scale, base.y}, top, 1.2, colour)
	}
}

// appear is how large a node shows as the map appears, 1 once it has: the springs
// first, then the versions and last those who use them, each with a little
// overshoot.
func (a *atlas) appear(n scene.Node) float32 {
	delay := [...]float32{scene.LayerProjects: 0.45, scene.LayerVersions: 0.22, scene.LayerPlugins: 0}[n.Layer]
	t := min(max((a.reveal-delay)/0.4, 0), 1)
	if t >= 1 {
		return 1
	}
	// Past the end and back, as the expressive springs of Material 3 go.
	u := t - 1
	return max(0, 1+u*u*(2.4*u+1.4))
}

// name is the name of a node as the map writes it.
func (a *atlas) name(n scene.Node) string {
	if n.Kind == scene.KindGlobal {
		return a.spec.Global
	}
	return n.Label
}

// node draws a node: its shape, with its name under it, or for a version its
// pill. Its shape grows as it appears and as it is pointed at, and its words move
// with it but keep their size: text drawn under a scale is a font of its own at
// every size on the way, whose glyphs stay in memory
// (docs/en/dev/memory.md#motion-and-memory). A name and an initial fade in once
// the shape is half grown, and a pill, whose text is in it, fades in whole and
// grows only as it is pointed at. The nodes of a crowded map only fade in, as a
// shape that grows is a new mask in the glyph atlas in every frame, and with many
// of them the atlas of a phone grows to hold them.
func (a *atlas) node(p *ui.Painter, cs *kit.Palette, n scene.Node, at point, runes int) {
	shown := a.looks[n.ID]
	grown := a.appear(n)
	if grown <= 0 {
		return
	}
	alpha := (1 - 0.6*shown.fade) * min(grown, 1)
	fade := func(by float32) func(ui.Color) ui.Color {
		// Text of no opacity at all would take the colour of the theme instead.
		if by < 0.02 {
			return nil
		}
		return func(c ui.Color) ui.Color { return c.Alpha(by) }
	}
	grow := growth{
		tint:  func(c ui.Color) ui.Color { return c.Alpha(alpha) },
		words: fade(alpha * min(max(grown*2-1, 0), 1)),
		pill:  fade(alpha),
		k:     (1 + 0.18*shown.grow) * grown,
		wide:  1 + 0.18*shown.grow,
	}
	if a.crowd != nil {
		grow.k = grow.wide
		at = onGrid(p, at)
	}
	a.shape(p, cs, n, at, runes, grow)
}

// growth is how a node shows as it appears and as it is pointed at.
type growth struct {
	// tint colours what is filled; words and pill colour a name or an initial and
	// the text of a pill, and are nil while it does not show.
	tint, words, pill func(ui.Color) ui.Color
	// k is how large its shape has grown, 1 at rest, and wide how large its pill
	// is.
	k, wide float32
}

// from is where a point of a node at rest, centred at c, lies once the node has
// grown.
func (g growth) from(c, p point) point { return point{c.x + (p.x-c.x)*g.k, c.y + (p.y-c.y)*g.k} }

// shape draws a node at its place.
func (a *atlas) shape(p *ui.Painter, cs *kit.Palette, n scene.Node, at point, runes int, g growth) {
	size := float32(nodeSize)
	switch n.Kind {
	case scene.KindGlobal:
		scaled(p, at, g.k, func() {
			p.Shadow(square(at, size*0.9), size*0.45, 0, 2, 6, 0, g.tint(black.Alpha(0.16)))
			shapeAt(p, shapes.ShapeCookie9.Cubics, at.x, at.y, size*1.3, 0, g.tint(cs.Primary))
			icon(p, "globalScope", at.x, at.y, size*0.66, g.tint(cs.OnPrimary))
		})
	case scene.KindProject:
		scaled(p, at, g.k, func() {
			p.Shadow(square(at, size), size*0.3, 0, 2, 6, 0, g.tint(black.Alpha(0.16)))
			p.Fill(square(at, size), g.tint(cs.PrimaryContainer), size*0.3)
			icon(p, "projects", at.x, at.y, size*0.62, g.tint(cs.OnPrimaryContainer))
			if n.State == scene.StateMissing {
				badge := point{at.x + size*0.45, at.y - size*0.45}
				p.Fill(square(badge, 15), g.tint(cs.Error), 7.5)
				icon(p, "warning", badge.x, badge.y, 11, g.tint(cs.OnError))
			}
		})
	case scene.KindVersion:
		a.version(p, cs, n, at, runes, g)
		return
	case scene.KindPlugin:
		if a.crowd != nil {
			a.tool(p, cs, n, at, runes, g)
			return
		}
		background, foreground := kit.AvatarColors(cs, n.Sdk)
		if n.State == scene.StateMissing {
			background, foreground = cs.ErrorContainer, cs.OnErrorContainer
		}
		scaled(p, at, g.k, func() {
			p.Shadow(square(at, size*0.8), size*0.4, 0, 2, 6, 0, g.tint(black.Alpha(0.14)))
			shapeAt(p, kit.DecorativeShape(n.Sdk).Cubics, at.x, at.y, size, 0, g.tint(background))
		})
		if g.words != nil {
			initial(p, n.Sdk, at, size, g.words(foreground))
		}
	}
	if a.ring == n.ID {
		scaled(p, at, g.k, func() { p.Stroke(square(at, size*1.45), cs.Secondary, size*0.5, 3) })
	}
	if g.words != nil {
		under := g.from(at, point{at.x, at.y + size*0.62 + 8*a.text})
		caption(p, cs, shorten(a.name(n), runes), under.x, under.y, atlasCaption*a.text, g.words)
	}
}

// initial draws the initial, or the two letters, of a plugin on its shape, size
// across, at the size that the avatars of the interface give it.
func initial(p *ui.Painter, sdk string, at point, size float32, col ui.Color) {
	label(p, kit.Initial(sdk), at.x, at.y, kit.ScaleSize(size*kit.InitialScale(sdk)), initialWeight, col)
}

// square is the square of side dp centred at a point.
func square(at point, side float32) ui.Rect {
	return ui.Rect{X: at.x - side/2, Y: at.y - side/2, W: side, H: side}
}

// version is a pill with the name of a version.
func (a *atlas) version(p *ui.Painter, cs *kit.Palette, n scene.Node, at point, runes int, g growth) {
	box := a.pill(p, cs, n.State, shorten(n.Label, runes), at, atlasCaption*a.text, g)
	if a.ring == n.ID {
		p.Stroke(ui.Rect{X: box.X - 4, Y: box.Y - 4, W: box.W + 8, H: box.H + 8}, cs.Secondary, box.H/2+4, 3)
	}
}

// pill is a pill with text, in the colours of state, as wide as g says; it
// returns where it is.
func (a *atlas) pill(p *ui.Painter, cs *kit.Palette, state scene.NodeState, text string, at point, size float32, g growth) ui.Rect {
	tint := g.tint
	background, foreground := cs.SecondaryContainer, cs.OnSecondaryContainer
	switch state {
	case scene.StateMissing:
		background, foreground = cs.ErrorContainer, cs.OnErrorContainer
	case scene.StateInstalling:
		background, foreground = cs.TertiaryContainer, cs.OnTertiaryContainer
	}
	span := ui.Span{Text: text, Font: kit.UIFamilies, Size: size, Weight: pillWeight}
	w, h := p.MeasureText(0, span)
	box := a.pillBox(w, h, at)
	box = ui.Rect{X: at.x + (box.X-at.x)*g.wide, Y: at.y + (box.Y-at.y)*g.wide, W: box.W * g.wide, H: box.H * g.wide}
	if a.crowd == nil {
		p.Shadow(box, box.H/2, 0, 1, 4, 0, tint(black.Alpha(0.14)))
	}
	p.Fill(box, tint(background), box.H/2)
	switch state {
	case scene.StateMissing:
		p.StrokeDashed(box, tint(cs.Error), box.H/2, 1.2)
	case scene.StateInstalling:
		// The wavy progress indicator of Material 3 Expressive, turning on a disc
		// at the corner.
		disc := point{box.X + box.W - 1, box.Y + 1}
		p.Fill(square(disc, 18), tint(cs.Tertiary), 9)
		wavyArc(p, disc, 4.8, 0.9, a.flow*5, 4.6, 1.8, tint(cs.OnTertiary))
	}
	if g.pill != nil {
		span.Color = g.pill(foreground)
		p.RichText(at.x-w/2, at.y-h/2, 0, span)
	}
	return box
}

// pillBox is where a pill around a text of w by h, centred at a point, lies; the
// pills of a crowded map, under the names of its plugins, are lower.
func (a *atlas) pillBox(w, h float32, at point) ui.Rect {
	above := float32(4)
	if a.crowd != nil {
		above = 2
	}
	return ui.Rect{X: at.x - (w+pillPadding)/2, Y: at.y - h/2 - above, W: w + pillPadding, H: h + 2*above}
}

// wavyArc draws an arc of a circle of radius r around c, sweeping from start by
// sweep radians, with a wave of the amplitude across it, in bars of width w.
func wavyArc(p *ui.Painter, c point, r, amplitude float32, start, sweep float64, w float32, col ui.Color) {
	const steps = 16
	var last point
	for i := range steps + 1 {
		a := start + sweep*float64(i)/steps
		radius := float64(r) + float64(amplitude)*math.Sin(a*7)
		next := point{c.x + float32(radius*math.Cos(a)), c.y + float32(radius*math.Sin(a))}
		if i > 0 {
			segment(p, last, next, w, col)
		}
		last = next
	}
}

// caption is the name under a node, on a ground that keeps it readable over what
// is behind it.
func caption(p *ui.Painter, cs *kit.Palette, text string, x, y, size float32, tint func(ui.Color) ui.Color) {
	span := ui.Span{Text: text, Font: kit.UIFamilies, Size: size, Weight: captionWeight, Color: tint(cs.OnSurface)}
	w, h := p.MeasureText(0, span)
	p.Fill(captionBox(w, h, x, y), tint(cs.Surface.Alpha(0.84)), h/2)
	p.RichText(x-w/2, y-h/2, 0, span)
}

// captionBox is the ground of a name of w by h centred at (x, y).
func captionBox(w, h, x, y float32) ui.Rect {
	return ui.Rect{X: x - w/2 - 4, Y: y - h/2, W: w + 8, H: h}
}

// shorten cuts text to runes characters, with an ellipsis.
func shorten(text string, runes int) string {
	if utf8.RuneCountInString(text) <= runes {
		return text
	}
	cut := []rune(text)[:max(runes-1, 1)]
	return strings.TrimRight(string(cut), "-+._ ") + "…"
}
