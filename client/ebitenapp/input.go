package ebitenapp

import (
	"github.com/hajimehoshi/ebiten/v2"
	"roguelike_demo/core/proto"
	"roguelike_demo/pkg/math2"
)

func ReadInput() proto.Cmd {
	var cmd proto.Cmd

	// restart
	if ebiten.IsKeyPressed(ebiten.KeyR) {
		cmd.Restart = true
		return cmd
	}

	// movement
	move := math2.Vec2{}
	if ebiten.IsKeyPressed(ebiten.KeyW) {
		move.Y -= 1
	}
	if ebiten.IsKeyPressed(ebiten.KeyS) {
		move.Y += 1
	}
	if ebiten.IsKeyPressed(ebiten.KeyA) {
		move.X -= 1
	}
	if ebiten.IsKeyPressed(ebiten.KeyD) {
		move.X += 1
	}
	cmd.MoveDir = move

	// aim & shoot
	mx, my := ebiten.CursorPosition()
	cmd.AimPos = math2.Vec2{X: float64(mx), Y: float64(my)}
	cmd.Shoot = ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
	cmd.EnterRoom = ebiten.IsKeyPressed(ebiten.KeyE)

	return cmd
}
