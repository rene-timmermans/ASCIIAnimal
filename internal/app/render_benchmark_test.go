package app

import (
	"fmt"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rene-timmermans/asciianimal/internal/config"
	"github.com/rivo/tview"
)

func BenchmarkStatusRendering(b *testing.B) {
	for _, stage := range []string{"egg", "adolescent", "adult"} {
		for _, size := range [][2]int{{80, 24}, {160, 50}} {
			b.Run(fmt.Sprintf("%s/%dx%d", stage, size[0], size[1]), func(b *testing.B) {
				a := &App{viewsList: make(map[string]*tview.List), Config: &config.Config{}, currentTamagotchi: newDefaultTamagotchi("Benchmark"), updateInterval: defaultUpdateInterval}
				a.currentTamagotchi.Stage, a.currentTamagotchi.Species = stage, "rabbit"
				_, page := a.statusPage()
				page.SetRect(0, 0, size[0], size[1])
				screen := tcell.NewSimulationScreen("UTF-8")
				if err := screen.Init(); err != nil {
					b.Fatal(err)
				}
				defer screen.Fini()
				screen.SetSize(size[0], size[1])
				page.Draw(screen)
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					a.updateSpriteView(a.spriteView)
					page.Draw(screen)
					screen.Show()
				}
			})
		}
	}
}
