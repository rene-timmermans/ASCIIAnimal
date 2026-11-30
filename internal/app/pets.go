package app

import (
	"fmt"
	"math/rand/v2"
	"strings"

	"github.com/rivo/uniseg"
)

var petSpecies = []string{"cat", "dog", "rabbit", "guinea_pig", "penguin"}
var growthStages = []string{"egg", "hatchling", "baby", "toddler", "youngster", "child", "preteen", "teen", "adolescent", "adult"}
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
// lies down and breathes (the inhale and sleep poses alternate), and the
// rabbit's upright ear flicks. Species without such a drawing keep their
// normal one. Slot positions are measured on the drawing actually shown.
func poseModel(t Tamagotchi, kind string, frame int) petModel {
	alive := t.IsAlive && t.Health > 0
	portraits, artwork := map[string][]string(nil), map[string][]string(nil)
	switch {
	case alive && kind == "sleep" && frame%2 == 0:
		portraits, artwork = inhalePortraits, inhaleArtwork
	case alive && kind == "sleep":
		portraits, artwork = sleepPortraits, sleepArtwork
	case alive && kind == "idle" && t.Species == "rabbit" && frame%24 >= 4 && frame%24 <= 6:
		portraits, artwork = flickPortraits, flickArtwork
	}
	if portraits[t.Species] == nil || artwork[t.Species] == nil {
		return animalModel(t)
	}
	return animalModelFrom(frameTemplate(portraitFrom(t, portraits, artwork), petArtSize(t)))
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
		if phase == 11 || phase == 12 {
			eyes = "-"
		}
		if t.Energy < 20 && phase >= 16 && phase <= 18 {
			eyes = "-"
			mouth = "o"
		}
		if t.Species == "guinea_pig" && phase >= 3 && phase <= 5 {
			mouth = "o"
		}
	}
	if alive && (kind == "sleep" || kind == "wash" || (kind == "idle" && frame%12 == 11)) {
		eyes = "-"
	}
	if alive && (kind == "food" || kind == "sleep") {
		if frame%2 == 0 {
			mouth = "o"
		} else {
			mouth = emotion.mouth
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
			if phase >= 3 && phase <= 6 && phase%2 == 1 {
				tail = "/"
			}
		case "dog":
			if t.Happiness >= 40 && phase >= 2 && phase <= 8 && phase%2 == 1 {
				tail = "\\"
			}
		case "rabbit":
			// The upright ear flicks: poseModel swaps in its bent drawing.
		case "guinea_pig":
			if phase == 4 {
				paw = "/"
			}
		case "penguin":
			if phase >= 4 && phase <= 7 {
				if phase%2 == 0 {
					paw = "/"
				} else {
					paw = "\\"
				}
			}
		}
	}

	if alive && (kind == "wash" || kind == "brush" || kind == "diaper" || kind == "food") {
		if frame%2 == 0 {
			paw = "/"
		} else {
			paw = "\\"
		}
	}
	if alive && kind == "refuse" && frame%2 == 1 && headFusedToBody(t.Species) {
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
	for i, line := range model.lines {
		line = strings.Replace(line, "{b}", emotion.brow, 1)
		rows[i] = strings.NewReplacer("{b}", emotion.rightBrow(), "{e}", eyes, "{m}", mouth, "{c}", " ", "{p}", paw, "{t}", tail, "{a}", ear).Replace(line)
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
		// A waddle moves the complete penguin, keeping its outline connected.
		if t.Species == "penguin" && phase >= 5 && phase <= 7 {
			for i := range rows {
				rows[i] = " " + rows[i]
			}
		}
	}
	if alive && kind == "refuse" && frame%2 == 1 && !headFusedToBody(t.Species) {
		// The head shakes; the body stays. The rabbit's jaw line (with the
		// tip of its lopped ear) sits one row below the mouth.
		last := model.mouthRow
		if t.Species == "rabbit" {
			last++
		}
		for i := 0; i <= last; i++ {
			rows[i] = "  " + rows[i]
		}
	}
	return padPoseInFrame(rows, petArtSize(t))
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
