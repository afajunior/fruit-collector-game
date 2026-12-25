package main

import (
	"log"

	"github.com/afajunior/fruit-collector-game/game"
	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	g, err := game.NewGame()
	if err != nil {
		log.Fatal(err)
	}
	g.SetupWindow()

	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
