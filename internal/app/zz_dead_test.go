package app

import (
	"fmt"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func dumpScreen(screen tcell.SimulationScreen) {
	cells, w, h := screen.GetContents()
	for y := 0; y < h; y++ {
		var b strings.Builder
		for x := 0; x < w; x++ {
			c := cells[y*w+x]
			if len(c.Runes) == 0 {
				b.WriteString("·")
			} else {
				b.WriteString(string(c.Runes))
			}
		}
		if s := strings.Trim(b.String(), " ·─│┌┐└┘"); s != "" {
			fmt.Printf("%2d|%s|\n", y, b.String())
		}
	}
}

func TestZZDeadScreen(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	screen.Init()
	defer screen.Fini()
	screen.SetSize(60, 20)
	a := testApp(t)
	p := a.currentTamagotchi
	p.Species, p.Stage, p.IsAlive, p.Health, p.Happiness = "cat", "baby", false, 0, 66
	a.spriteView = nil
	_, page := a.statusPage()
	page.SetRect(0, 0, 120, 20)
	screen.SetSize(120, 20)
	page.Draw(screen)
	screen.Show()
	dumpScreen(screen)
}
