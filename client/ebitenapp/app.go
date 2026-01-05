package ebitenapp

import (
	"github.com/hajimehoshi/ebiten/v2"
	"roguelike_demo/core/game"
	"roguelike_demo/core/proto"
)

type App struct {
	g *game.Game

	lastSnap  game.Snapshot
	lastEvent []proto.Event
}

func NewApp(g *game.Game) *App {
	return &App{g: g}
}

func (a *App) Update() error {
	cmd := ReadInput()
	a.lastEvent = a.g.Step(cmd)
	a.lastSnap = a.g.Snapshot()
	_ = a.lastEvent // 现在先不处理事件，后面做音效/屏幕震动会用到
	return nil
}

func (a *App) Draw(screen *ebiten.Image) {
	Render(screen, a.lastSnap)
}

func (a *App) Layout(outW, outH int) (int, int) {
	// 跟 core 世界一致
	return int(a.g.Snapshot().WorldW), int(a.g.Snapshot().WorldH)
}
