package app

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"time"

	"github.com/rivo/uniseg"
)

var petSpecies = []string{"cat", "dog", "rabbit", "guinea_pig", "penguin"}

// Each threshold is the pet's total age on the game clock.
var growthAges = []time.Duration{
	0,                // egg
	30 * time.Minute, // hatchling
	2 * time.Hour,    // baby
	7 * time.Hour,    // toddler
	15 * time.Hour,   // youngster
	31 * time.Hour,   // child
	55 * time.Hour,   // preteen
	103 * time.Hour,  // teen
	175 * time.Hour,  // adolescent
	247 * time.Hour,  // adult
}

var growthStages = []string{"egg", "hatchling", "baby", "toddler", "youngster", "child", "preteen", "teen", "adolescent", "adult"}

// Legacy day thresholds are retained only for importing pre-clock saves.
var growthDays = []int{0, 1, 2, 3, 4, 5, 7, 9, 12, 14}

func randomSpecies() string { return petSpecies[rand.IntN(len(petSpecies))] }
func knownSpecies(species string) bool {
	for _, s := range petSpecies {
		if s == species {
			return true
		}
	}
	return false
}
func growthIndex(stage string) int {
	for i, s := range growthStages {
		if stage == s {
			return i
		}
	}
	return 0
}
func needsDiaper(t Tamagotchi) bool { return growthIndex(t.Stage) < 3 }
func ageCareLevel(t Tamagotchi) int {
	if needsDiaper(t) {
		return t.Diaper
	}
	return t.Grooming
}
func ageCareLabel(t Tamagotchi) string {
	if needsDiaper(t) {
		return "Diaper"
	}
	return "Brushing"
}
func ageCareIcon(t Tamagotchi) string {
	if needsDiaper(t) {
		return "🧷"
	}
	return "🪮"
}
func ageCareKind(t Tamagotchi) string {
	if needsDiaper(t) {
		return "diaper"
	}
	return "brush"
}
func hygieneLevel(t Tamagotchi) int { return min(t.Cleanliness, ageCareLevel(t)) }

func speciesLabel(t Tamagotchi) string {
	if growthIndex(t.Stage) == 0 {
		return "Mystery egg"
	}
	switch t.Species {
	case "cat":
		return "Cat"
	case "dog":
		return "Dog"
	case "rabbit":
		return "Rabbit"
	case "guinea_pig":
		return "Guinea pig"
	case "penguin":
		return "Penguin (Tux)"
	default:
		return "Tamagotchi"
	}
}

type petModel struct {
	lines                                                                []string
	faceRow, mouthRow, mouthCol, waistRow, careCol, eyeCol, secondEyeCol int
}

func animalModel(t Tamagotchi) petModel {
	return animalModelFrom(frameTemplate(portraitFor(t), petArtSize(t)))
}

// poseModel is the drawing an action shows at a given frame: asleep the pet
// lies down and breathes (the inhale and sleep poses alternate), and while
// idle the rabbit's upright ear flicks, the dog wags its whole tail, the cat
// swishes its tail and Tux beats his flippers. Species without such a
// drawing keep their normal one. Slot positions are measured on the drawing
// actually shown.
func poseModel(t Tamagotchi, kind string, frame int) petModel {
	alive := t.IsAlive && t.Health > 0
	portraits, artwork := map[string][]string(nil), map[string][]string(nil)
	switch {
	case alive && kind == "sleep" && frame%2 == 0:
		portraits, artwork = inhalePortraits, inhaleArtwork
	case alive && kind == "sleep":
		portraits, artwork = sleepPortraits, sleepArtwork
	case alive && kind == "idle":
		portraits, artwork = idlePose(t, frame%24)
	}
	if portraits[t.Species] == nil || artwork[t.Species] == nil {
		return animalModel(t)
	}
	// A pose may leave its bottom rows empty (the cat's tail swept up off
	// the floor); keep them, so the pet does not drop in its frame.
	rows := portraitFrom(t, portraits, artwork)
	for rest := len(portraitFor(t)); len(rows) < rest; {
		rows = append(rows, "")
	}
	return animalModelFrom(frameTemplate(rows, petArtSize(t)))
}

// idlePose picks the alternative drawing for one phase of the idle cycle
// (24 frames), or nil for the normal one. Playful moves (wagging, flapping)
// need a pet that is at least content.
func idlePose(t Tamagotchi, phase int) (portraits, artwork map[string][]string) {
	content := t.Happiness >= 40
	switch t.Species {
	case "rabbit":
		if phase >= 4 && phase <= 6 {
			return flickPortraits, flickArtwork
		}
	case "dog":
		// The whole tail swings up and back down, four beats.
		if content && phase >= 2 && phase <= 9 && phase%2 == 1 {
			return wagPortraits, wagArtwork
		}
	case "cat":
		// The tail sweeps up behind the back; the flicked tip (phases 13
		// and 17) leads into and out of the swish.
		if phase >= 14 && phase <= 16 {
			return swishPortraits, swishArtwork
		}
	case "penguin":
		// Down, out, up, out, up, out, down: the whole flipper beats.
		if content && phase >= 3 && phase <= 7 {
			if phase%2 == 0 {
				return flapupPortraits, flapupArtwork
			}
			return flapPortraits, flapArtwork
		}
	}
	return nil, nil
}

// halfShut is the in-between stage of a blink: the lid halfway down over
// an open eye. Eyes that are already narrow go straight to closed.
func halfShut(eye string) string {
	switch eye {
	case "●":
		return "◒"
	case "⋂":
		return "◠"
	}
	return eye
}

func animalModelFrom(rows []string) petModel {
	model := petModel{lines: rows}
	for row, line := range rows {
		if strings.Contains(line, "{e}") {
			model.faceRow = row
			model.eyeCol = slotColumn(line, "{e}")
			model.secondEyeCol = slotColumn(strings.Replace(line, "{e}", "o", 1), "{e}")
		}
		if col := slotColumn(line, "{m}"); col >= 0 {
			model.mouthRow = row
			model.mouthCol = col
		}
		if col := slotColumn(line, "{c}"); col >= 0 {
			model.waistRow = row
			model.careCol = col
		}
	}
	return model
}

// aaStyleArt reports whether the pet is drawn in the sparse 2channel AA style,
// which now covers every form of all five species.
func aaStyleArt(p Tamagotchi) bool {
	return knownSpecies(p.Species)
}

// slotColumn returns the terminal cell column of slot in an art template, or -1.
// Byte offsets are wrong once wide or multi-byte glyphs (katakana, ／) precede
// the slot, and every placeholder before it occupies a single cell.
func slotColumn(line, slot string) int {
	index := strings.Index(line, slot)
	if index < 0 {
		return -1
	}
	return uniseg.StringWidth(slotPlaceholders.Replace(line[:index]))
}

var slotPlaceholders = strings.NewReplacer("{b}", " ", "{e}", " ", "{m}", " ", "{c}", " ", "{p}", " ", "{t}", " ", "{a}", " ")

func animalPose(t Tamagotchi, kind string, frame int) []string {
	model := poseModel(t, kind, frame)
	alive := t.IsAlive && t.Health > 0
	emotion := expressionFor(t.Happiness, alive)
	eyes, mouth := emotion.eyes, emotion.mouth
	phase := frame % 24
	if alive && kind == "idle" {
		// Two blinks per cycle, each through a half-shut lid.
		switch phase {
		case 11, 22:
			eyes = "-"
		case 10, 12, 21, 23:
			eyes = halfShut(eyes)
		}
		if t.Energy < 20 && phase >= 16 && phase <= 18 {
			eyes = "-"
			mouth = "o"
		}
		if t.Species == "guinea_pig" && phase >= 3 && phase <= 5 {
			mouth = "o"
		}
	}
	if alive && (kind == "sleep" || kind == "wash") {
		eyes = "-"
	}
	if alive && kind == "sleep" {
		if frame%2 == 0 {
			mouth = "o"
		} else {
			mouth = emotion.mouth
		}
	}
	if alive && kind == "food" {
		// The mouth opens for the food coming in, then the jaw chews.
		switch {
		case frame < eatBiteFrame && frame%2 == 0:
		case frame < eatBiteFrame:
			mouth = "o"
		case frame%2 == 0:
			mouth = "o"
		default:
			mouth = "ω"
		}
	}
	paw, tail, ear := "_", ")", ")"
	if t.Species == "dog" {
		tail = "/"
	}
	if t.Species == "rabbit" {
		tail = "o" // cotton tail
	}
	if alive && kind == "idle" {
		switch t.Species {
		case "cat":
			// The tip flicks; phases 13 and 17 frame the swish.
			if phase == 3 || phase == 5 || phase == 13 || phase == 17 {
				tail = "/"
			}
		case "guinea_pig":
			if phase == 4 {
				paw = "/"
			}
		}
		// The dog's wag, the rabbit's ear and Tux's flippers are drawings of
		// their own: see idlePose.
	}

	if alive && (kind == "wash" || kind == "brush" || kind == "diaper" || kind == "food") {
		if frame%2 == 0 {
			paw = "/"
		} else {
			paw = "\\"
		}
	}
	turned := alive && kind == "refuse" && frame%2 == 1
	turned = turned || (alive && kind == "food" && frame >= eatLeanFrame)
	turned = turned || (alive && kind == "idle" && popcorning(t, phase) && phase == 15)
	if turned && headFusedToBody(t.Species) {
		lines := make([]string, len(model.lines))
		for i, line := range model.lines {
			if i >= model.faceRow-1 && i <= model.mouthRow {
				line = turnFace(line)
			}
			lines[i] = line
		}
		model.lines = lines
	}
	rows := make([]string, len(model.lines))
	replacer := strings.NewReplacer("{b}", emotion.rightBrow(), "{e}", eyes, "{m}", mouth, "{c}", " ", "{p}", paw, "{t}", tail, "{a}", ear)
	for i, line := range model.lines {
		line = strings.Replace(line, "{b}", emotion.brow, 1)
		rows[i] = replacer.Replace(line)
		if aaStyleArt(t) && t.Species == "cat" && tail != ")" {
			// The AA cat's tail ends in つ with nothing after it; a flick lifts
			// the tip to ノ, which is just as wide, so nothing shifts.
			rows[i] = strings.Replace(rows[i], "つ", "ノ", 1)
		}
	}
	if alive && kind == "sleep" && !aaStyleArt(t) {
		// The paws settle on the ground; mouth and chest move with each breath.
		// The sparse AA drawings have no paw outline there, so a lone bracket
		// would float; their breathing comes from the mouth alone.
		if frame%2 == 1 {
			rows[model.waistRow] = replacePetCells(rows[model.waistRow], model.careCol, "(")
		}
	}
	// The bath tub, the brush and the diaper are drawn over the whole scene
	// by renderActionSprite.
	if alive && kind == "idle" {
		rows = addPetTear(rows, model, t, phase)
		// Young animals briefly wobble on short legs; adults stay grounded.
		if growthIndex(t.Stage) <= 2 && phase >= 5 && phase <= 7 {
			for i := range rows {
				rows[i] = " " + rows[i]
			}
		}
		// Tux waddles: his body sways right and left over feet that stay
		// planted.
		if t.Species == "penguin" && phase >= 8 && phase <= 11 {
			rows = swayBody(rows, phase%2 == 0)
		}
		// The rabbit's whiskers twitch with its nose.
		if t.Species == "rabbit" && (phase == 13 || phase == 15) {
			for i := range rows {
				rows[i] = strings.NewReplacer("ミ", "三", "彡", "三").Replace(rows[i])
			}
		}
		if popcorning(t, phase) && phase != 16 {
			rows = popcornJump(rows)
		}
	}
	// Refusing, the head shakes; eating, it leans to the food. The body
	// stays. The rabbit's jaw line (with the tip of its lopped ear) sits one
	// row below the mouth.
	shift := ""
	switch {
	case alive && kind == "refuse" && frame%2 == 1:
		shift = "  "
	case alive && kind == "food" && frame >= eatLeanFrame:
		shift = " "
	}
	if shift != "" && !headFusedToBody(t.Species) {
		last := model.mouthRow
		if t.Species == "rabbit" {
			last++
		}
		for i := 0; i <= last; i++ {
			rows[i] = shift + rows[i]
		}
	}
	return padPoseInFrame(rows, petArtSize(t))
}

// The food scene: the food drops in front of the face and the pet leans to
// it; then the food is in its mouth, showing between bites while the jaw
// chews, and at last crumbs fall. One frame is 250 ms and the meal takes 3 s.
const eatLeanFrame, eatBiteFrame, eatGoneFrame = 2, 6, 10

// popcorning reports whether a guinea pig does its happy jumps in this idle
// phase: only when it is happy and has the energy for it.
func popcorning(t Tamagotchi, phase int) bool {
	return t.Species == "guinea_pig" && growthIndex(t.Stage) >= 2 && t.Happiness >= 60 && t.Energy >= 20 && phase >= 14 && phase <= 17
}

// popcornJump lifts the whole drawing one row, with little lines below the
// feet where it pushed off. It stays put when there is no free row above.
func popcornJump(rows []string) []string {
	top, bottom := poseRows(rows)
	if top == 0 || len(rows) == 0 || strings.TrimSpace(rows[0]) != "" {
		return rows
	}
	marks := strings.Map(func(r rune) rune {
		switch r {
		case '(', ')', ' ':
			return ' '
		}
		return '\''
	}, rows[bottom])
	out := append(append([]string{}, rows[1:bottom+1]...), marks)
	return append(out, rows[bottom+1:]...)
}

// swayBody moves every row but the feet (the last drawn row) one cell to
// the right, or to the left when there is a free cell for it.
func swayBody(rows []string, right bool) []string {
	_, feet := poseRows(rows)
	out := append([]string{}, rows...)
	for i := 0; i < feet; i++ {
		if !right && out[i] != "" && !strings.HasPrefix(out[i], " ") {
			return rows
		}
	}
	for i := 0; i < feet; i++ {
		switch {
		case right:
			out[i] = " " + out[i]
		case out[i] != "":
			out[i] = out[i][1:]
		}
	}
	return out
}

// headFusedToBody reports whether the head has no neck to turn on, so that
// shifting it would tear the outline (the guinea pig's loaf, Tux's body).
// Those turn their face inside the head instead.
func headFusedToBody(species string) bool {
	return species == "guinea_pig" || species == "penguin"
}

// turnFace moves the face on one template row a cell to the right inside
// the head: brows, eyes, the mouth or beak and the whiskers, with the eye
// patches and beak edges that hug them. The outline stays where it is. A
// row is left alone when there is no free cell after the face.
func turnFace(line string) string {
	start, end := -1, -1
	for _, slot := range []string{"{b}", "{e}", "{m}"} {
		if i := strings.Index(line, slot); i >= 0 && (start < 0 || i < start) {
			start = i
		}
		if i := strings.LastIndex(line, slot); i >= 0 && i+len(slot) > end {
			end = i + len(slot)
		}
	}
	if start < 0 {
		return line
	}
	if i := strings.Index(line, "ミ"); i >= 0 && i < start {
		start = i
	}
	if i := strings.LastIndex(line, "彡"); i >= 0 && i+len("彡") > end {
		end = i + len("彡")
	}
	if start > 0 && strings.ContainsAny(line[start-1:start], "(<") {
		start--
	}
	if end < len(line) && strings.ContainsAny(line[end:end+1], ")>") {
		end++
	}
	if end >= len(line) || line[end] != ' ' {
		return line
	}
	return line[:start] + " " + line[start:end] + line[end+1:]
}

// A tear starts at an eye and follows a short path down the cheek. Each cycle
// has a pause; very unhappy pets shed a second tear from the other eye.
func addPetTear(rows []string, model petModel, pet Tamagotchi, phase int) []string {
	if pet.Happiness >= 20 {
		return rows
	}
	first := 7
	if pet.Happiness <= 0 {
		first = 3
	}
	step := phase - first
	column := model.eyeCol
	if pet.Happiness <= 0 && phase >= 15 {
		step = phase - 15
		column = model.secondEyeCol
	}
	if step < 0 || step >= 4 {
		return rows
	}
	row := model.faceRow + 1 + step
	if row >= len(rows) {
		return rows
	}
	if step > 1 {
		column = max(0, column-step+1)
	}
	rows[row] = replacePetCells(rows[row], column, "💧")
	return rows
}

// Use the scene's grapheme-aware cell overlay for both ASCII and wide emoji.
func replacePetCells(line string, column int, mark string) string {
	scene := newSpriteScene()
	scene.put(0, 0, line)
	scene.put(column, 0, mark)
	width := min(sceneWidth, max(uniseg.StringWidth(line), column+uniseg.StringWidth(mark)))
	return strings.Join(scene[0][:width], "")
}

func stageLabel(t Tamagotchi) string {
	return fmt.Sprintf("%s (%d/10)", t.Stage, growthIndex(t.Stage)+1)
}

// eggArt is the shared mystery egg, generated by scripts/aa_cat.py: a pointed
// top, a broad base and the widest point just below the middle. Rows 4, 5 and
// 6 hold brows, eyes and mouth.
var eggArt = `          .-.
       .'     '.
     /           \
    /             \
   /    {b}     {b}    \
  |     {e}     {e}     |
  |        {m}        |
   \               /
    '.           .'
      '-._____.-'`

func eggPose(t Tamagotchi, kind string, frame int) []string {
	emotion := expressionFor(t.Happiness, t.IsAlive && t.Health > 0)
	eyes, mouth := emotion.eyes, emotion.mouth
	if t.IsAlive && (kind == "sleep" || kind == "wash" || (kind == "idle" && frame%12 == 11)) {
		eyes = "-"
	}
	if t.IsAlive && (kind == "food" || kind == "sleep") {
		mouth = "o"
		if frame%2 == 1 {
			mouth = emotion.mouth
		}
	}

	// The template's slots give the face; columns are measured, not assumed.
	template := strings.Split(eggArt, "\n")
	model := petModel{faceRow: 5, mouthRow: 6, waistRow: 7}
	model.eyeCol = slotColumn(template[5], "{e}")
	model.secondEyeCol = slotColumn(strings.Replace(template[5], "{e}", "o", 1), "{e}")
	model.mouthCol = slotColumn(template[6], "{m}")
	rows := make([]string, len(template))
	for i, line := range template {
		line = strings.Replace(line, "{b}", emotion.brow, 1)
		rows[i] = strings.NewReplacer("{b}", emotion.rightBrow(), "{e}", eyes, "{m}", mouth).Replace(line)
	}
	if (kind == "wash" || kind == "brush" || kind == "diaper") && frame%2 == 1 {
		// The egg rocks in its bath, under the brush and while it is changed;
		// the tub, brush and diaper are drawn over the scene by
		// renderActionSprite.
		for i := range rows {
			rows[i] = " " + rows[i]
		}
	}
	if kind == "refuse" && frame%2 == 1 {
		// The egg has no separate head: it wobbles as a whole.
		for i := range rows {
			rows[i] = " " + rows[i]
		}
	}
	if t.IsAlive && t.Health > 0 && kind == "idle" {
		rows = addPetTear(rows, model, t, frame%24)
	}

	return poseFrame(rows, petArtSize(t))
}

// Keep all rows equally wide so tview centers the whole animal as one figure.
func normalizePose(rows []string) []string {
	width := 0
	for _, line := range rows {
		width = max(width, uniseg.StringWidth(line))
	}
	for i, line := range rows {
		rows[i] = line + strings.Repeat(" ", width-uniseg.StringWidth(line))
	}
	return rows
}
