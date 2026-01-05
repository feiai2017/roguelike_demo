package sim

import "roguelike_demo/pkg/math2"

type Player struct {
	Pos     math2.Vec2
	HP      int
	IFrames int
	FireCD  int
}

type Enemy struct {
	Pos math2.Vec2
	HP  int
}

type Bullet struct {
	Pos math2.Vec2
	Vel math2.Vec2
	TTL int
}

type World struct {
	Cfg Config

	Tick int

	Player Player
	Enemy  Enemy

	Bullets []Bullet

	GameOver bool
}
