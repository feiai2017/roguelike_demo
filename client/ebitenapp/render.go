package ebitenapp

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"roguelike_demo/core/game"
)

func Render(screen *ebiten.Image, s game.Snapshot) {
	// background
	screen.Fill(color.RGBA{20, 20, 24, 255})

	// player (blink when iframes)
	playerCol := color.RGBA{80, 200, 120, 255}
	if s.IFrames > 0 && (s.Tick/5)%2 == 0 {
		playerCol = color.RGBA{80, 200, 120, 80}
	}
	ebitenutil.DrawCircle(screen, s.PlayerPos.X, s.PlayerPos.Y, s.PlayerR, playerCol)

	for _, e := range s.Enemies {
		col := color.RGBA{220, 80, 80, 255} // minion
		r := s.EnemyR
		if e.IsHead {
			col = color.RGBA{200, 60, 220, 255} // head颜色
			r = s.EnemyR * 1.2
		}
		ebitenutil.DrawCircle(screen, e.Pos.X, e.Pos.Y, r, col)
	}

	// bullets
	for _, b := range s.Bullets {
		ebitenutil.DrawCircle(screen, b.Pos.X, b.Pos.Y, s.BulletR, color.RGBA{230, 230, 90, 255})
	}

	// HUD
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("HP: %d  EnemyHP: %d  Bullets: %d", s.PlayerHP, s.EnemyHP, len(s.Bullets)), 12, 10)
	ebitenutil.DebugPrintAt(screen, "WASD move | Hold LMB shoot | R restart", 12, 30)
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("State:%d Enemies:%d", s.State, len(s.Enemies)), 12, 65)

	if s.GameOver {
		ebitenutil.DebugPrintAt(screen, "GAME OVER - Press R to restart", int(s.WorldW/2)-140, int(s.WorldH/2)-10)
	}

	// 房间提示
	switch s.State {
	case 0:
		ebitenutil.DebugPrintAt(screen, "LOBBY - Press E to enter the room", 12, 50)
	case 1:
		ebitenutil.DebugPrintAt(screen, "IN ROOM - Kill the Head to clear", 12, 50)
	case 2:
		ebitenutil.DebugPrintAt(screen, "ROOM CLEARED - Press E to return lobby", 12, 50)
	}

	// Head HP bar (only in room)
	if s.State == 1 && s.HeadMaxHP > 0 {
		drawHPBar(screen, 12, 80, 280, 12, s.HeadHP, s.HeadMaxHP)
		ebitenutil.DebugPrintAt(screen, fmt.Sprintf("Head HP: %d/%d", s.HeadHP, s.HeadMaxHP), 12, 96)
	}
}

func drawHPBar(screen *ebiten.Image, x, y, w, h int, hp, max int) {
	if max <= 0 {
		return
	}
	if hp < 0 {
		hp = 0
	}
	ratio := float64(hp) / float64(max)
	if ratio < 0 {
		ratio = 0
	}
	if ratio > 1 {
		ratio = 1
	}

	// 背景
	ebitenutil.DrawRect(screen, float64(x), float64(y), float64(w), float64(h), color.RGBA{60, 60, 60, 255})
	// 前景
	fw := int(float64(w) * ratio)
	ebitenutil.DrawRect(screen, float64(x), float64(y), float64(fw), float64(h), color.RGBA{200, 80, 80, 255})
}
