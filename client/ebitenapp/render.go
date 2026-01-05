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

	// enemy
	ebitenutil.DrawCircle(screen, s.EnemyPos.X, s.EnemyPos.Y, s.EnemyR, color.RGBA{220, 80, 80, 255})

	// bullets
	for _, b := range s.Bullets {
		ebitenutil.DrawCircle(screen, b.Pos.X, b.Pos.Y, s.BulletR, color.RGBA{230, 230, 90, 255})
	}

	// HUD
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("HP: %d  EnemyHP: %d  Bullets: %d", s.PlayerHP, s.EnemyHP, len(s.Bullets)), 12, 10)
	ebitenutil.DebugPrintAt(screen, "WASD move | Hold LMB shoot | R restart", 12, 30)

	if s.GameOver {
		ebitenutil.DebugPrintAt(screen, "GAME OVER - Press R to restart", int(s.WorldW/2)-140, int(s.WorldH/2)-10)
	}
}
