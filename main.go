// Entry point for the application

package main 

import (
	"log"
	"github.com/hajimehoshi/ebiten/v2"
)

type Game struct{}

func (g *Game) Update() error {
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return 240, 320
}

func main() {
	game := &Game{}
	ebiten.SetWindowSize(240, 320)
	ebiten.SetWindowTitle("Tetrigo!")

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}