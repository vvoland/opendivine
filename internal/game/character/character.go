// SPDX-License-Identifier: GPL-3.0-only

package character

import (
	"bytes"
	"fmt"
	"image"
	"log"
	"math"
	"os"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"grono.dev/opendivine/pkg/assets/agentclass"
	"grono.dev/opendivine/pkg/assets/heroes"
	"grono.dev/opendivine/pkg/skill"
)

// Character is a renderable + animated entity built from one or more hero-bank
// layers.
// Used for the player and for any NPC that draws from static\heroes\*.
type Character struct {
	Startup        *agentclass.HeroStats
	StartingSkills [2]skill.ID
	Portrait       int

	X, Y     float64 // world position
	Dir      int     // 0..7 iso facing, clockwise from E (0=E, 2=S, 4=W, 6=N)
	Moving   bool
	Combat   bool
	AnimTick int
	AnimIdx  int
	AnimSlot int                // engine anim slot (0 = 'B' unarmed stand idle; slot 11 'G' is a move-style anim, NOT idle — re_docs/render-hero.md)
	Equip    CharacterEquipment // currently-equipped items
	Layers   []heroLayer

	// Keep sub-octant movement for rendering without changing save or debug directions.
	dirFraction float64

	// StandingSprite is the current precomposed NPC frame.
	StandingSprite *ebiten.Image
	Frozen         bool
	Mirrored       bool

	// dirCounts: per-anim-slot direction count loaded from
	// data.000's AgentClasses section ("Hero" class)
	// Indexed by AnimSlot (0..18); 0 = slot disabled.
	// See pkg/assets/agentclass.
	dirCounts [19]uint8
	playback  [19]byte

	// PinAnim: when true, Step() does not advance/reset AnimSlot,
	// AnimIdx, or AnimTick, used by the -walk and -dir debug
	// flags so a forced animation state stays put across frames.
	PinAnim bool

	// ForceSlot: when >= 0, override AnimSlot to this value while still letting
	// Step advance AnimIdx so the cycle plays.
	ForceSlot int

	// The composite-frame point that maps to the world standing position.
	ClassAnchorX, ClassAnchorY int

	// The composite bounds can be asymmetric around the standing point.
	CompMaxWidth, CompMaxHeight int
}

// CameraTarget centers scripted cutaways on the NPC's sprite.
func (c *Character) CameraTarget() (float64, float64) {
	bias := float64(c.ClassAnchorY) - float64(c.CompMaxHeight)/2
	return c.X, c.Y - bias
}

// Measure the sole midpoint across idle legs once, not on every stepping
// foot. The shipped keys have no Center line (re_docs/render-hero.md).
func (l *heroLayer) standingPoint() (image.Point, bool) {
	i, ok := l.byName["MBA0"]
	if !ok {
		return image.Point{}, false
	}

	group := l.key.Groups[i]

	var x, y, count int

	for frame := group.Start; frame < group.End && frame < len(l.idc); frame++ {
		rec := l.idc[frame]

		im, err := l.bic.Frame(rec, frame)
		if err != nil {
			continue
		}

		w, h := im.Bounds().Dx(), im.Bounds().Dy()
		left, right := w, 0

		var sole [2]int

		for row := max(0, h-15); row < h; row++ {
			for col := range w {
				if im.NRGBAAt(col, row).A == 0 {
					continue
				}

				left, right = min(left, col), max(right, col+1)
				if col < w/2 {
					sole[0] = row + 1
				} else {
					sole[1] = row + 1
				}
			}
		}

		if right == 0 {
			continue
		}

		x += 2*int(rec.XMin) + left + right
		y += 2*int(rec.YMin) + sole[0] + sole[1]
		count++
	}

	if count == 0 {
		return image.Point{}, false
	}

	return image.Pt((x+count)/(2*count), (y+count)/(2*count)), true
}

// heroLayer is one body/equipment layer in a character's composite stack.
// Each variant of a class (.bic file) lives as one layer.
// Frames are decoded on demand and cached as ebiten.Images.
type heroLayer struct {
	variant string // "A".."E"
	key     *heroes.Key
	idc     []heroes.IDCRecord
	bic     *heroes.BIC
	frames  map[int]*ebiten.Image
	byName  map[string]int // .key group name → index into key.Groups
}

// Load opens one or more hero-bank layers for a class.
// The shared <class>.key file lists groups for ALL appearance variants (the 3rd
// char of every group name is the variant letter), so we filter per layer
// before constructing the BIC reader.
func Load(gameDir, class string, variants ...string) (*Character, error) {
	dir := gameDir + "/static/heroes"

	keyData, err := os.ReadFile(fmt.Sprintf("%s/%s.key", dir, class))
	if err != nil {
		return nil, fmt.Errorf("character %s key: %w", class, err)
	}

	k, err := heroes.DecodeKey(bytes.NewReader(keyData))
	if err != nil {
		return nil, fmt.Errorf("character %s decode key: %w", class, err)
	}

	c := &Character{Dir: 2, ForceSlot: -1} // default south-facing
	// Load per-anim-slot direction counts from data.000's AgentClasses section.
	if dataF, err := os.Open(gameDir + "/main/startup/data.000"); err == nil {
		if hero, err := agentclass.ReadHero(dataF); err == nil {
			c.dirCounts = hero.DirCounts
			c.playback = hero.Playback
			c.Startup = hero.Startup
		}

		dataF.Close()
	}

	c.CompMaxWidth, c.CompMaxHeight = k.MaxWidth, k.MaxHeight

	c.ClassAnchorX, c.ClassAnchorY = k.MaxWidth/2, k.MaxHeight

	for _, variant := range variants {
		v := strings.ToLower(variant)

		filt := &heroes.Key{
			MaxWidth:  k.MaxWidth,
			MaxHeight: k.MaxHeight,
			CenterX:   k.CenterX,
			CenterY:   k.CenterY,
		}
		for _, gr := range k.Groups {
			if len(gr.Name) >= 3 && strings.ToLower(gr.Name[2:3]) == v {
				filt.Groups = append(filt.Groups, gr)
			}
		}

		idcData, err := os.ReadFile(fmt.Sprintf("%s/%s%s.idc", dir, class, variant))
		if err != nil {
			return nil, fmt.Errorf("character %s%s idc: %w", class, variant, err)
		}

		idc, err := heroes.DecodeIDC(bytes.NewReader(idcData))
		if err != nil {
			return nil, fmt.Errorf("character %s%s decode idc: %w", class, variant, err)
		}

		bicData, err := os.ReadFile(fmt.Sprintf("%s/%s%s.bic", dir, class, variant))
		if err != nil {
			return nil, fmt.Errorf("character %s%s bic: %w", class, variant, err)
		}

		bic, err := heroes.OpenBIC(bicData, filt, idc)
		if err != nil {
			return nil, fmt.Errorf("character %s%s open bic: %w", class, variant, err)
		}

		c.Layers = append(c.Layers, heroLayer{
			variant: variant,
			key:     filt,
			idc:     idc,
			bic:     bic,
			frames:  map[int]*ebiten.Image{},
		})
	}
	// Build per-variant group-name → key index map so the composer
	// (composeLayerFrames) can look up groups by name like "MAA0" .key files
	// are case-mixed (warm.key has lowercase "maa0", surm.key has "mya0"); the
	// engine uses _stricmp in FUN_0050ac30, so normalise to uppercase here and
	// on lookup.
	for li := range c.Layers {
		c.Layers[li].byName = map[string]int{}
		for gi, gr := range c.Layers[li].key.Groups {
			c.Layers[li].byName[strings.ToUpper(gr.Name)] = gi
		}

		if feet, ok := c.Layers[li].standingPoint(); ok {
			c.ClassAnchorX, c.ClassAnchorY = feet.X, feet.Y
		}
	}

	return c, nil
}

// Step advances the idle, walk or run animation.
// Call once per Update with the movement delta (zero when idle).
// Updates Dir/Moving/Anim* state.
//
// When ForceSlot >= 0, AnimSlot is held to that value (debug) the tick still
// advances so the animation cycles.
func (c *Character) Step(dx, dy float64, running bool) {
	moving := dx != 0 || dy != 0
	if c.PinAnim {
		c.Moving = moving
		return
	}

	if moving {
		c.Face(dx, dy)
	}

	c.Moving = moving
	slot := 0

	switch {
	case c.ForceSlot >= 0:
		slot = c.ForceSlot
	case moving && running && c.Combat:
		slot = 13
	case moving && running:
		slot = 12
	case moving && c.Combat:
		slot = 11
	case moving:
		slot = 1
	case c.Combat:
		slot = 6
	}

	c.advance(slot)
}

// Footfall marks two contacts per leg animation cycle, once per frame
// even when playback holds a pose across multiple simulation ticks.
func (c *Character) Footfall() bool {
	if !c.Moving || c.PinAnim || c.AnimTick != 0 {
		return false
	}

	_, frames := c.layerSequence(0)
	if frames < 2 {
		return false
	}

	phase := c.AnimIdx % frames

	return phase == frames/4 || phase == 3*frames/4
}

func (c *Character) Face(dx, dy float64) {
	heading := math.Atan2(dy, dx) / (math.Pi / 4)
	octant := math.Round(heading)
	c.Dir = (int(octant) + 8) % 8
	c.dirFraction = heading - octant
}

// Attack plays one punch or weapon swing and reports when it finishes.
func (c *Character) Attack(dx, dy float64) bool {
	c.Moving = false
	c.Face(dx, dy)
	c.advance(2)
	_, frames := c.layerSequence(0)

	return c.AnimIdx >= frames
}

// ScriptAction plays a stationary action with the hero's equipped layers.
// Report completion after the last frame has been displayed.
func (c *Character) ScriptAction(slot int) bool {
	c.Moving = false
	c.advance(slot)
	_, frames := c.layerSequence(0)

	return c.AnimIdx >= frames
}

func (c *Character) advance(slot int) {
	if c.AnimSlot != slot {
		c.AnimSlot = slot
		c.AnimTick, c.AnimIdx = 0, 0

		return
	}

	c.AdvancePlayback(c.playbackFlags(), c.directionCount())
}

func (c *Character) directionCount() int {
	if c.AnimSlot >= 0 && c.AnimSlot < len(c.dirCounts) && c.dirCounts[c.AnimSlot] > 0 {
		return int(c.dirCounts[c.AnimSlot])
	}

	return 20
}

// PlaybackPeriod returns the number of simulation ticks per pose, or zero
// for a frozen action. In smooth mode only 20-direction animations bypass
// the alternate-tick gate (div.exe 0x448727).
func PlaybackPeriod(flags byte, directions int) int {
	if flags&4 != 0 {
		return 0
	}

	period := 1
	if directions != 20 {
		period = 2
	}

	if flags&2 != 0 {
		period *= 4
	} else if flags&1 != 0 {
		period *= 2
	}

	return period
}

func (c *Character) AdvancePlayback(flags byte, directions int) {
	period := PlaybackPeriod(flags, directions)
	if period == 0 {
		return
	}

	c.AnimTick++
	if c.AnimTick >= period {
		c.AnimTick = 0
		c.AnimIdx++
	}
}

func (c *Character) playbackFlags() byte {
	if c.AnimSlot < 0 || c.AnimSlot >= len(c.playback) {
		return 0
	}

	return c.playback[c.AnimSlot]
}

// layerFrame picks the IDC frame id for the given layer index given the
// character's current animation slot, direction, and equipment.
// Returns -1 if the layer doesn't apply (composer skipped it, or the named
// group doesn't exist in this variant's filtered key).
//
// The composer (composeLayerNames) gives per-variant group names like "MAA0" /
// "MGB0" / "MGD0".
// Each layer looks up the group by name in its own key and emits the first
// frame of the requested direction sub-group.
func (c *Character) layerFrame(li int) int {
	start, frames := c.layerSequence(li)
	if start < 0 {
		return -1
	}

	return start + c.PlaybackFrame(frames, c.playbackFlags())
}

// PlaybackFrame resolves the current frame of a repeating action.
func (c *Character) PlaybackFrame(frames int, flags byte) int {
	return pingPongOrLoop(c.AnimIdx, frames, flags&0x10 != 0)
}

func (c *Character) layerSequence(li int) (int, int) {
	if li >= len(c.Layers) {
		return -1, 0
	}

	l := c.Layers[li]
	if l.key == nil {
		return -1, 0
	}

	names := composeLayerNames(c.AnimSlot, c.Equip)
	// Variants A, B, C, D, E live in layers 0..4, find which slot
	// in the names array corresponds to this layer's variant.
	want := variantSlot(l.variant)
	if want < 0 || names[want] == "" {
		return -1, 0
	}

	name := strings.ToUpper(names[want])

	gi, ok := l.byName[name]
	if !ok {
		// Group missing for this variant (e.g. wizf has no MGD groups for the
		// idle face).
		// Fall back to the same-action variant-A name with the requested action
		// letter rewritten to 'A' (walk), so layer D shows the walk-cycle face
		// during idle.
		// Empirically: classes that lack a per-action face group reuse MAD
		// frames for that action.
		if len(name) >= 2 {
			fallback := "MA" + name[2:]
			if gi2, ok2 := l.byName[fallback]; ok2 {
				gi = gi2
				ok = true
			}
		}

		if !ok {
			return -1, 0
		}
	}

	grp := l.key.Groups[gi]
	// FUN_0050ac30 divides the group's total frame count by `param_7`
	// (directions) and treats each stride as one direction, directions are
	// concatenated within the single named group.
	// The 4th char of the group name is the equipment/variation index stamped
	// in by FUN_00439b70 (e.g. MGB0/MGB1/MGB2/MGB3 are different
	// torso-equipment variants of the G action, each carrying ALL directions).
	//
	// Per-anim-slot direction count comes from data.000's AgentClasses block
	// (see pkg/assets/agentclass).
	dirCount := c.directionCount()
	framesPerDir := max((grp.End-grp.Start)/dirCount, 1)
	// Clockwise from east to counter-clockwise from north. Round only
	// after mapping the full heading to the animation's direction count.
	heading := float64(c.Dir) + c.dirFraction
	fromNorth := (6 - heading) * float64(dirCount) / 8
	engineDir := (int(math.Floor(fromNorth+0.5)) + dirCount) % dirCount

	return grp.Start + engineDir*framesPerDir, framesPerDir
}

func pingPongOrLoop(animIdx, n int, pingPong bool) int {
	if n <= 1 {
		return 0
	}

	if !pingPong {
		f := animIdx % n
		if f < 0 {
			f += n
		}

		return f
	}

	period := 2 * (n - 1)

	phase := animIdx % period
	if phase < 0 {
		phase += period
	}

	if phase >= n {
		return period - phase
	}

	return phase
}

func variantSlot(v string) int {
	if len(v) == 0 {
		return -1
	}

	switch v[0] {
	case 'A', 'a':
		return 0
	case 'B', 'b':
		return 1
	case 'C', 'c':
		return 2
	case 'D', 'd':
		return 3
	case 'E', 'e':
		return 4
	}

	return -1
}

func (c *Character) layerSprite(layer, frame int) (*ebiten.Image, heroes.IDCRecord) {
	var rec heroes.IDCRecord
	if layer >= len(c.Layers) {
		return nil, rec
	}

	l := c.Layers[layer]
	if l.bic == nil || frame < 0 || frame >= len(l.idc) {
		return nil, rec
	}

	rec = l.idc[frame]
	if img, ok := l.frames[frame]; ok {
		return img, rec
	}

	src, err := l.bic.Frame(rec, frame)
	if err != nil {
		log.Printf("character layer %d frame %d: %v", layer, frame, err)
		l.frames[frame] = nil

		return nil, rec
	}

	img := ebiten.NewImageFromImage(src)
	l.frames[frame] = img

	return img, rec
}

// Draw aligns every layer to the same standing point in world coordinates.
// It returns true if anything was drawn.
func (c *Character) Draw(screen *ebiten.Image, zoom float64, worldToScreen func(wx, wy float64) (float64, float64)) bool {
	if c.StandingSprite != nil {
		x, y := worldToScreen(c.X-float64(c.ClassAnchorX), c.Y-float64(c.ClassAnchorY))

		op := &ebiten.DrawImageOptions{}
		if c.Mirrored {
			op.GeoM.Scale(-1, 1)
			op.GeoM.Translate(float64(c.StandingSprite.Bounds().Dx()), 0)
		}

		op.GeoM.Scale(zoom, zoom)
		op.GeoM.Translate(x, y)

		if c.Frozen {
			op.ColorScale.Scale(0.35, 0.8, 1, 1)
		}

		screen.DrawImage(c.StandingSprite, op)

		return true
	}

	// Each layer's IDC record carries (XMin, YMin, Width, Height) in COMPOSITE
	// coordinates.
	// The agent's world (X, Y) maps to the per-class composite anchor
	// (ClassAnchorX, ClassAnchorY).
	// Therefore each layer's world top-left is:
	//   (X + XMin - ClassAnchorX, Y + YMin - ClassAnchorY)
	// and its bbox is Width × Height.  Engine ref: FUN_0050ac30
	drewAny := false

	for li := range c.Layers {
		fid := c.layerFrame(li)
		if fid < 0 {
			continue
		}

		img, rec := c.layerSprite(li, fid)
		if img == nil {
			continue
		}

		tlX := c.X + float64(int(rec.XMin)-c.ClassAnchorX)
		tlY := c.Y + float64(int(rec.YMin)-c.ClassAnchorY)
		sx, sy := worldToScreen(tlX, tlY)
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(zoom, zoom)
		op.GeoM.Translate(sx, sy)
		screen.DrawImage(img, op)

		drewAny = true
	}

	return drewAny
}
