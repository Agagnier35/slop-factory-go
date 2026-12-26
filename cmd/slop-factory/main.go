package main

import (
	"flag"
	"log"

	"github.com/hajimehoshi/ebiten/v2"

	"slop-factory/internal/game"
)

func main() {
	var smokeUpdateLimit int
	flag.IntVar(&smokeUpdateLimit, "smoke-updates", 0, "exit successfully after this many engine updates (window smoke test)")
	flag.IntVar(&smokeUpdateLimit, "smoke-frames", 0, "legacy alias for -smoke-updates; counts updates, not rendered frames")
	flag.Parse()
	ebiten.SetTPS(game.UpdatesPerSecond)
	ebiten.SetWindowSize(1104, 852)
	ebiten.SetWindowTitle("Slop Factory Go")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	if err := ebiten.RunGame(game.New(smokeUpdateLimit)); err != nil {
		log.Fatal(err)
	}
}
