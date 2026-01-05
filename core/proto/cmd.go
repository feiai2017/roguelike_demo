package proto

import "roguelike_demo/pkg/math2"

type Cmd struct {
	MoveDir   math2.Vec2
	AimPos    math2.Vec2
	Shoot     bool
	Restart   bool
	EnterRoom bool // NEW: 按 E 进入/离开房间
}
