package sim

import "roguelike_demo/pkg/math2"

type Player struct {
	Pos     math2.Vec2
	HP      int
	IFrames int
	FireCD  int
}

type EnemyKind int

const (
	EnemyMinionMelee EnemyKind = iota
	EnemyHeadElite
)

type Enemy struct {
	Pos    math2.Vec2
	HP     int
	MaxHP  int
	Kind   EnemyKind
	IsHead bool

	// Head专用：召唤与技能
	SummonCD    int // tick倒计时，到0召唤
	EnrageCD    int // tick倒计时，到0进入狂暴
	EnrageTicks int // 狂暴剩余持续
}

type Bullet struct {
	Pos math2.Vec2
	Vel math2.Vec2
	TTL int
}

type World struct {
	Cfg  Config
	Tick int

	Player  Player
	Enemies []Enemy

	Bullets []Bullet

	GameOver bool

	// NEW: 房间是否结束（由sim设置，由game消费）
	RoomCleared bool
}
