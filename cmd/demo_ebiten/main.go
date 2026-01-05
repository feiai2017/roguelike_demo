package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"roguelike_demo/client/ebitenapp"
	"roguelike_demo/core/game"
)

func main() {
	g := game.New(game.DefaultGameConfig())
	app := ebitenapp.NewApp(g)

	ebiten.SetWindowSize(960, 540)
	ebiten.SetWindowTitle("Roguelike Demo - Step1 (Go Core + Ebiten Client)")
	ebiten.SetTPS(60)

	if err := ebiten.RunGame(app); err != nil {
		log.Fatal(err)
	}
}
