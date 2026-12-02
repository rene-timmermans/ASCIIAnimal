package app

import (
	"strings"
	"time"

	"github.com/rivo/uniseg"
)

const sceneWidth, sceneHeight = 68, 40

// A fixed-size scene preserves the pet's position while its body animates.
// Grapheme widths keep emoji food and the egg aligned with terminal cells.
type spriteScene [sceneHeight][sceneWidth]string

func newSpriteScene() *spriteScene {
	s := &spriteScene{}
	for y := range s {
		for x := range s[y] {
			s[y][x] = " "
		}
	}
	return s
}
func (s *spriteScene) put(x, y int, text string) {
	if y < 0 || y >= sceneHeight {
		return
	}
	g := uniseg.NewGraphemes(text)
	for g.Next() {
		cell := g.Str()
		width := uniseg.StringWidth(cell)
		if width < 1 {
			continue
		}
		if x >= 0 && x+width <= sceneWidth {
			for i := 0; i < width; i++ {
				s.clearCell(x+i, y)
			}
			s[y][x] = cell
			for i := 1; i < width; i++ {
				s[y][x+i] = ""
			}
		}
		x += width
	}
}

// Erasing a wide glyph must also erase its continuation cell.
func (s *spriteScene) clearCell(x, y int) {
	start := x
	for start > 0 && s[y][start] == "" {
		start--
	}
	width := uniseg.StringWidth(s[y][start])
	for i := start; i < min(sceneWidth, start+max(1, width)); i++ {
		s[y][i] = " "
	}
}

func mouthColumn(stage string) int {
	switch stage {
	case "egg", "":
		return 2
	case "baby":
		return 3
	case "child":
		return 4
	case "teen":
		return 5
	default:
		return 6
	}
}

func (s *spriteScene) String() string {
	rows := make([]string, sceneHeight)
	for y := range s {
		rows[y] = strings.Join(s[y][:], "")
	}
	return strings.Join(rows, "\n")
}

// Change the actual face and silhouette, keeping each life stage recognizable.
func actionPose(t Tamagotchi, kind string, frame int) []string {
	if growthIndex(t.Stage) == 0 {
		return eggPose(t, kind, frame)
	}
	if knownSpecies(t.Species) {
		return animalPose(t, kind, frame)
	}
	lines := strings.Split(strings.Trim(renderTamagotchiSprite(t), "\n"), "\n")
	if !t.IsAlive {
		return lines
	}
	closed := kind == "sleep" || kind == "wash" || frame%5 == 4
	eyes := "o"
	if closed {
		eyes = "-"
	}
	mouth := "o"
	if frame%2 == 1 {
		mouth = "-"
	}
	if kind == "wash" && frame%2 == 0 {
		mouth = "v"
	}
	switch t.Stage {
	case "egg", "":
		lines[1] = " /" + eyes + eyes + "\\"
		lines[2] = " \\" + mouth + "_/"
	case "baby":
		lines[1] = " _(" + eyes + eyes + ")_"
		lines[2] = "(  " + mouth + "  )"
	case "child":
		lines[1] = " ( " + eyes + " " + eyes + " )"
		lines[2] = " /  " + mouth + "  \\"
	case "teen":
		lines[1] = "  ( " + eyes + " " + eyes + " )"
		lines[2] = "  /| " + mouth + " |\\"
	default:
		lines[1] = "  ( " + eyes + "   " + eyes + " )"
		lines[2] = "  /|  " + mouth + "  |\\"
	}
	if kind == "sleep" && frame%2 == 0 {
		// A fuller chest on inhalation; the next pose exhales and settles.
		switch t.Stage {
		case "baby":
			lines[2] = "(   o   )"
		case "child":
			lines[2] = " / (o) \\"
		case "teen":
			lines[2] = " / | o | \\"
		case "adult":
			lines[2] = " / |  o  | \\"
		}
	}
	if kind == "brush" || kind == "diaper" {
		// The pet shifts its feet while its coat is brushed.
		last := len(lines) - 1
		if frame%2 == 0 {
			lines[last] = "  _/   \\_"
		} else {
			lines[last] = "   \\___/"
		}
	}
	return lines
}

func renderActionSprite(t Tamagotchi, kind string, index int, elapsed time.Duration) string {
	if !t.IsAlive {
		return renderTamagotchiSprite(t)
	}
	frame := int(maxDuration(0, elapsed) / (250 * time.Millisecond))
	pose := actionPose(t, kind, frame)
	s := newSpriteScene()
	width := 0
	for _, line := range pose {
		width = max(width, uniseg.StringWidth(line))
	}
	canvas := actionSceneSize(t)
	x, y := (canvas.width-width)/2, 1
	mouthRow := 6
	if growthIndex(t.Stage) > 0 && knownSpecies(t.Species) {
		mouthRow = animalModel(t).mouthRow
	}
	for row, line := range pose {
		s.put(x, y+row, line)
	}
	switch kind {
	case "food":
		if growthIndex(t.Stage) == 0 {
			// The egg's face sits in the template's rows, below any padding
			// of its age frame.
			mouthRow = len(pose) - len(strings.Split(eggArt, "\n")) + 6
		}
		addFood(s, actionPose(t, "food", 0), x, y, frame, mouthRow, eatingMouth(t, mouthRow), strings.Fields(availableFoods[index].Name)[0])
	case "sleep":
		// Keep the Zzz beside the top of the head, wherever the drawing sits in
		// its age frame; breathing comes from the body.
		if frame%2 == 0 {
			top, _ := poseRows(pose)
			_, right := cellSpan(pose[top])
			s.put(min(x+right+2, canvas.width-3), max(0, y+top-1), "Zzz")
		}
	case "wash":
		if growthIndex(t.Stage) == 0 || knownSpecies(t.Species) {
			addBathTub(s, pose, x, y, frame)
		}
	case "brush":
		if growthIndex(t.Stage) == 0 || knownSpecies(t.Species) {
			addBrush(s, pose, x, y, frame, mouthRow+1)
		}
	case "diaper":
		if growthIndex(t.Stage) == 0 || knownSpecies(t.Species) {
			addDiaper(s, pose, x, y, frame)
		}
	}
	rows := make([]string, canvas.height)
	for row := range rows {
		rows[row] = strings.Join(s[row][:canvas.width], "")
	}
	return strings.Join(rows, "\n")
}

// poseRows returns the first and last rows that contain any drawing.
func poseRows(pose []string) (top, bottom int) {
	top, bottom = -1, -1
	for row, line := range pose {
		if strings.TrimSpace(line) != "" {
			if top < 0 {
				top = row
			}
			bottom = row
		}
	}
	return max(0, top), max(0, bottom)
}

// cellSpan returns the first and last terminal cells of a line that are not
// blank, or (-1, -1) for a blank line.
func cellSpan(line string) (first, last int) {
	first, last = -1, -1
	column := 0
	g := uniseg.NewGraphemes(line)
	for g.Next() {
		cell := g.Str()
		width := uniseg.StringWidth(cell)
		if cell != " " && width > 0 {
			if first < 0 {
				first = column
			}
			last = column + width - 1
		}
		column += width
	}
	return first, last
}

// blank reports whether a scene cell is empty, so effects never cover the pet.
func (s *spriteScene) blank(x, y int) bool {
	return y >= 0 && y < sceneHeight && x >= 0 && x < sceneWidth && s[y][x] == " "
}

// addFood drops the food beside the face, clear of the head, where it
// waits while the pet leans in. Then the pet takes it: the food sits in its
// mouth on every other frame, the chewing jaw shows in between, and when it
// is gone crumbs fall below the mouth. mouthCol is the mouth's column in the
// leaning pose, or -1 when it cannot be found; the food then stays beside
// the face.
func addFood(s *spriteScene, rest []string, x, y, frame, mouthRow, mouthCol int, icon string) {
	if mouthRow < 0 || mouthRow >= len(rest) {
		return
	}
	// Clear of the head on every row the food passes on its way down.
	right := -1
	for r := max(0, mouthRow-eatLeanFrame); r <= mouthRow; r++ {
		_, last := cellSpan(rest[r])
		right = max(right, last)
	}
	if right < 0 {
		return
	}
	col := min(x+right+2, sceneWidth-uniseg.StringWidth(icon))
	row := y + mouthRow
	if frame >= eatBiteFrame && mouthCol >= 0 {
		col = x + mouthCol
	}
	switch {
	case frame < eatLeanFrame:
		s.put(col, row-eatLeanFrame+frame, icon)
	case frame < eatBiteFrame:
		s.put(col, row, icon)
	case frame < eatGoneFrame:
		if frame%2 == 0 || mouthCol < 0 {
			s.put(col, row, icon)
		}
	default:
		for i, dx := range []int{0, 2} {
			r := row + 1 + (frame-eatGoneFrame+i)%3
			if s.blank(col+dx, r) {
				s.put(col+dx, r, ".")
			}
		}
	}
}

// eatingMouth finds the mouth in the leaning, chewing pose: the one cell of
// the mouth row that differs between the open jaw and the chewing one. It
// returns -1 when there is no such single cell.
func eatingMouth(t Tamagotchi, mouthRow int) int {
	open, chew := actionPose(t, "food", eatBiteFrame), actionPose(t, "food", eatBiteFrame+1)
	if mouthRow < 0 || mouthRow >= len(open) || mouthRow >= len(chew) {
		return -1
	}
	a, b := lineCells(open[mouthRow]), lineCells(chew[mouthRow])
	found := -1
	for col := 0; col < max(len(a), len(b)); col++ {
		var ca, cb string
		if col < len(a) {
			ca = a[col]
		}
		if col < len(b) {
			cb = b[col]
		}
		if ca != cb {
			if found >= 0 {
				return -1
			}
			found = col
		}
	}
	return found
}

// lineCells splits a line into terminal cells; a wide glyph takes its cell
// and an empty continuation cell.
func lineCells(line string) []string {
	var cells []string
	g := uniseg.NewGraphemes(line)
	for g.Next() {
		width := uniseg.StringWidth(g.Str())
		if width < 1 {
			continue
		}
		cells = append(cells, g.Str())
		for i := 1; i < width; i++ {
			cells = append(cells, "")
		}
	}
	return cells
}

// addBathTub seats the pet in a tub of suds: the water hides the lower body,
// foam shimmers on the surface and bubbles rise beside the pet.
func addBathTub(s *spriteScene, pose []string, x, y, frame int) {
	top, bottom := poseRows(pose)
	depth := max(3, (bottom-top+1)/4)
	surface := bottom - depth + 1
	// The tub fits the body at the waterline; everything below the surface,
	// tail and paws included, is under water.
	first, last := cellSpan(pose[surface])
	if first < 0 {
		return
	}
	left, right := max(0, x+first-3), min(sceneWidth-1, x+last+3)
	for row := surface; row <= bottom+1; row++ {
		for col := x; col < min(sceneWidth, x+uniseg.StringWidth(pose[min(row, bottom)])); col++ {
			s.clearCell(col, y+row)
		}
	}
	// Foam crests drift sideways each frame; the walls stay put.
	for col := left; col <= right; col++ {
		foam := "~"
		switch (col + frame) % 5 {
		case 1:
			foam = "o"
		case 3:
			foam = "O"
		}
		s.put(col, y+surface, foam)
	}
	for row := surface + 1; row <= bottom+1; row++ {
		if row == bottom+1 {
			s.put(left+1, y+row, `\`+strings.Repeat("_", max(0, right-left-3))+`/`)
		} else {
			s.put(left, y+row, "|")
			s.put(right, y+row, "|")
		}
	}
	// Bubbles rise in three columns and pop after three rows.
	for i, col := range []int{left + 1, (left + right) / 2, right - 1} {
		step := (frame + i*2) % 4
		if step == 3 {
			continue
		}
		bubble := []string{"o", "O", "."}[step]
		row := y + surface - 1 - step
		for offset := 0; offset < 4; offset++ {
			if s.blank(col+offset, row) {
				s.put(col+offset, row, bubble)
				break
			}
			if s.blank(col-offset, row) {
				s.put(col-offset, row, bubble)
				break
			}
		}
	}
}

// addBrush strokes a brush down the body, one row per frame, from just below
// the mouth to the bottom, then starts the next stroke at the top again, the
// way fur is brushed. It never covers the face, and loose fur is left behind
// where the brush has just been.
func addBrush(s *spriteScene, pose []string, x, y, frame, minRow int) {
	const brush = "[IIII]="
	top, bottom := poseRows(pose)
	start := min(bottom, max(minRow, top+1))
	end := max(start, bottom-1)
	// A straight stroke: one column, centred on the body halfway down.
	first, last := cellSpan(pose[(start+end)/2])
	if first < 0 {
		return
	}
	col := max(0, min(sceneWidth-len(brush), x+(first+last)/2-len(brush)/2))
	row := start + frame%(end-start+1)
	s.put(col, y+row, brush)
	if row > start {
		for _, mark := range []struct {
			dx   int
			text string
		}{{-2, "~"}, {len(brush) + 1, ","}} {
			if s.blank(col+mark.dx, y+row-1) {
				s.put(col+mark.dx, y+row-1, mark.text)
			}
		}
	}
}

// addDiaper changes the diaper in four steps: the dirty one sits round the
// bottom with a whiff of stink, slides off to the side, a fresh one slides
// in from the other side and then sits snugly with a little sparkle.
func addDiaper(s *spriteScene, pose []string, x, y, frame int) {
	top, bottom := poseRows(pose)
	band := max(top, bottom-1)
	left, right := sceneWidth, -1
	for row := band; row <= bottom; row++ {
		if first, last := cellSpan(pose[row]); first >= 0 {
			left, right = min(left, first), max(right, last)
		}
	}
	if right < 0 {
		return
	}
	left, right = x+left-1, x+right+1
	width := right - left + 1
	fill, offset := "=", 0
	switch {
	case frame < 5:
		fill = ":."
	case frame < 8:
		fill, offset = ":.", 3*(frame-4) // the old one slides off to the right
	case frame < 10:
		offset = -3 * (10 - frame) // the fresh one slides in from the left
	}
	drawDiaper(s, left+offset, y+band, y+bottom, width, fill)
	switch {
	case frame < 5:
		// Stink rises beside the dirty diaper.
		for i, col := range []int{left - 2, right + 2} {
			row := y + band - 1 - (frame+i)%2
			if s.blank(col, row) {
				s.put(col, row, "~")
			}
		}
	case frame >= 10 && frame%2 == 0:
		for _, col := range []int{left - 2, right + 2} {
			if s.blank(col, y+band) {
				s.put(col, y+band, "*")
			}
		}
	}
}

// drawDiaper draws a diaper from column left over the band and bottom rows,
// clipped to the scene.
func drawDiaper(s *spriteScene, left, bandRow, bottomRow, width int, fill string) {
	band := []rune(`\` + strings.Repeat(fill, width)[:max(0, width-2)] + `/`)
	seat := []rune(" " + `\` + strings.Repeat("_", max(0, width-4)) + `/`)
	for i, r := range band {
		if col := left + i; col >= 0 && col < sceneWidth {
			s.clearCell(col, bandRow)
			s.put(col, bandRow, string(r))
		}
	}
	if bottomRow == bandRow {
		return
	}
	for i, r := range seat {
		if col := left + i; col >= 0 && col < sceneWidth {
			s.clearCell(col, bottomRow)
			if r != ' ' {
				s.put(col, bottomRow, string(r))
			}
		}
	}
}
