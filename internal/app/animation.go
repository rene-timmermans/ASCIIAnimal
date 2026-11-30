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
	mouthRow, mouthCol := 6, 12
	if growthIndex(t.Stage) > 0 && knownSpecies(t.Species) {
		model := animalModel(t)
		mouthRow, mouthCol = model.mouthRow, model.mouthCol
	}
	for row, line := range pose {
		s.put(x, y+row, line)
	}
	switch kind {
	case "food":
		// Hold the selected food at the mouth instead of flying it across the scene.
		if elapsed < 1500*time.Millisecond && frame%2 == 0 {
			icon := strings.Fields(availableFoods[index].Name)[0]
			s.put(x+mouthCol, y+mouthRow, icon)
		}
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

// addBrush sweeps a brush back and forth across the middle of the body and
// leaves a tuft of loose fur behind it. It stays at or below minRow, so it
// never covers the face of a pet with a big head and a small body.
func addBrush(s *spriteScene, pose []string, x, y, frame, minRow int) {
	const brush = "[IIII]="
	top, bottom := poseRows(pose)
	row := min(bottom, max(minRow, top+(bottom-top)*3/5))
	first, last := cellSpan(pose[row])
	if first < 0 {
		return
	}
	from := max(0, x+first-1)
	to := max(from, min(sceneWidth-len(brush), x+last-len(brush)+2))
	span := max(1, (to-from)/2)
	// Ping-pong: two cells per frame, out and back again.
	step := frame % (2 * span)
	if step > span {
		step = 2*span - step
	}
	col := from + 2*step
	if col > to {
		col = to
	}
	s.put(col, y+row, brush)
	tuft := col - 2
	if frame%(2*span) >= span {
		tuft = col + len(brush) + 1
	}
	for _, mark := range []struct {
		dx, dy int
		text   string
	}{{0, -1, "~"}, {1, 1, ","}} {
		if s.blank(tuft+mark.dx, y+row+mark.dy) {
			s.put(tuft+mark.dx, y+row+mark.dy, mark.text)
		}
	}
}
