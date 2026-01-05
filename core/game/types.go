package game

import "roguelike_demo/pkg/math2"

type Snapshot struct {
	Tick int

	WorldW float64
	WorldH float64

	PlayerPos math2.Vec2
	PlayerHP  int
	PlayerR   float64
	IFrames   int

	EnemyPos math2.Vec2
	EnemyHP  int
	EnemyR   float64

	Bullets []BulletSnap
	BulletR float64

	GameOver bool
}

type BulletSnap struct {
	Pos math2.Vec2
}
