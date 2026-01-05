package sim

import (
	"math"
	"math/rand"

	"roguelike_demo/core/proto"
	"roguelike_demo/pkg/math2"
)

func ResetWorld(w *World, rng *rand.Rand) {
	w.Tick = 0
	w.GameOver = false
	w.Bullets = w.Bullets[:0]

	// Player spawn center
	w.Player = Player{
		Pos:     math2.Vec2{w.Cfg.WorldW * 0.5, w.Cfg.WorldH * 0.5},
		HP:      w.Cfg.PlayerHP,
		IFrames: 0,
		FireCD:  0,
	}

	SpawnEnemy(w, rng)
}

func StartSingleRoom(w *World, rng *rand.Rand) {
	// 清理战斗残留
	w.Tick = 0
	w.GameOver = false
	w.RoomCleared = false
	w.Bullets = w.Bullets[:0]
	w.Enemies = w.Enemies[:0]

	// 玩家放中间
	w.Player.Pos = math2.Vec2{w.Cfg.WorldW * 0.5, w.Cfg.WorldH * 0.5}
	w.Player.IFrames = 0
	w.Player.FireCD = 0
	if w.Player.HP <= 0 {
		w.Player.HP = w.Cfg.PlayerHP
	}

	// 生成一个Head（精英）
	head := Enemy{
		Pos:    spawnAtEdge(w, rng),
		HP:     20,
		MaxHP:  20,
		Kind:   EnemyHeadElite,
		IsHead: true,

		// 召唤：每 90 tick 召一个近战小怪（约1.5秒）
		SummonCD: 90,

		// 技能：每 180 tick 狂暴一次，持续 60 tick（约3秒触发一次，持续1秒）
		EnrageCD:    180,
		EnrageTicks: 0,
	}
	w.Enemies = append(w.Enemies, head)
}

func spawnAtEdge(w *World, rng *rand.Rand) math2.Vec2 {
	side := rng.Intn(4)
	var x, y float64
	switch side {
	case 0:
		x = float64(rng.Intn(int(w.Cfg.WorldW)))
		y = 20
	case 1:
		x = float64(rng.Intn(int(w.Cfg.WorldW)))
		y = w.Cfg.WorldH - 20
	case 2:
		x = 20
		y = float64(rng.Intn(int(w.Cfg.WorldH)))
	default:
		x = w.Cfg.WorldW - 20
		y = float64(rng.Intn(int(w.Cfg.WorldH)))
	}
	return math2.Vec2{X: x, Y: y}
}

func SpawnEnemy(w *World, rng *rand.Rand) {
	// spawn near edges to avoid instant contact
	side := rng.Intn(4)
	var x, y float64
	switch side {
	case 0: // top
		x = float64(rng.Intn(int(w.Cfg.WorldW)))
		y = 20
	case 1: // bottom
		x = float64(rng.Intn(int(w.Cfg.WorldW)))
		y = w.Cfg.WorldH - 20
	case 2: // left
		x = 20
		y = float64(rng.Intn(int(w.Cfg.WorldH)))
	default: // right
		x = w.Cfg.WorldW - 20
		y = float64(rng.Intn(int(w.Cfg.WorldH)))
	}

	// 现在 World 没有 w.Enemy 了，改为 append 到 w.Enemies
	// Demo目标：每个战斗房间至少要有一个 Head（精英）
	headHP := 20
	e := Enemy{
		Pos:   math2.Vec2{X: x, Y: y},
		HP:    headHP,
		MaxHP: headHP,

		IsHead: true,
		Kind:   EnemyHeadElite, // 如果你还没定义 EnemyKind，可以先删掉这一行

		// Head技能/召唤（先写死一条规则）
		SummonCD:    90,  // 每 90 tick 召唤一次
		EnrageCD:    180, // 每 180 tick 狂暴一次
		EnrageTicks: 0,
	}

	w.Enemies = append(w.Enemies, e)
}

func Step(w *World, rng *rand.Rand, cmd proto.Cmd) []proto.Event {
	w.Tick++

	events := make([]proto.Event, 0, 8)

	if w.GameOver {
		// allow restart command even when game over (handled at game layer)
		return events
	}

	// cooldowns
	if w.Player.IFrames > 0 {
		w.Player.IFrames--
	}
	if w.Player.FireCD > 0 {
		w.Player.FireCD--
	}

	// 1) Move player
	move := cmd.MoveDir
	if move.X != 0 || move.Y != 0 {
		move = move.Norm().Mul(w.Cfg.PlayerSpeed)
		w.Player.Pos = w.Player.Pos.Add(move)
	}
	w.Player.Pos.X = math2.Clamp(w.Player.Pos.X, w.Cfg.PlayerR, w.Cfg.WorldW-w.Cfg.PlayerR)
	w.Player.Pos.Y = math2.Clamp(w.Player.Pos.Y, w.Cfg.PlayerR, w.Cfg.WorldH-w.Cfg.PlayerR)

	// 2) Shoot (hold)
	if cmd.Shoot && w.Player.FireCD <= 0 {
		dir := cmd.AimPos.Sub(w.Player.Pos).Norm()
		if dir.Len() > 0 {
			b := Bullet{
				Pos: w.Player.Pos.Add(dir.Mul(w.Cfg.PlayerR + w.Cfg.BulletR + 2)),
				Vel: dir.Mul(w.Cfg.BulletSpeed),
				TTL: w.Cfg.BulletTTLTicks,
			}
			w.Bullets = append(w.Bullets, b)
			w.Player.FireCD = w.Cfg.FireIntervalTicks
			events = append(events, proto.EventShotFired{})
		}
	}

	// 3) Enemies update (chase + head skills)
	for i := range w.Enemies {
		e := &w.Enemies[i]
		if e.HP <= 0 {
			continue
		}

		// 目标方向：都追玩家
		dir := w.Player.Pos.Sub(e.Pos).Norm()

		speed := w.Cfg.EnemySpeed
		// Head 狂暴加速（技能）
		if e.IsHead {
			if e.EnrageTicks > 0 {
				speed = w.Cfg.EnemySpeed * 2.2
				e.EnrageTicks--
			}
			// 倒计时触发狂暴
			if e.EnrageCD > 0 {
				e.EnrageCD--
			}
			if e.EnrageCD == 0 {
				e.EnrageTicks = 60
				e.EnrageCD = 180
				events = append(events, proto.EventEnemySpawned{}) // 这里先复用占位，后面可换专门Event
			}

			// 召唤小怪
			if e.SummonCD > 0 {
				e.SummonCD--
			}
			if e.SummonCD == 0 {
				// 召唤 1 只近战小怪（写死）
				spawnMinionAround(w, rng, *e)
				e.SummonCD = 90
			}
		}

		e.Pos = e.Pos.Add(dir.Mul(speed))
	}

	// 4) Bullets update & hit any enemy
	alive := w.Bullets[:0]
	for i := range w.Bullets {
		b := w.Bullets[i]
		b.Pos = b.Pos.Add(b.Vel)
		b.TTL--

		if b.TTL <= 0 || b.Pos.X < -20 || b.Pos.X > w.Cfg.WorldW+20 || b.Pos.Y < -20 || b.Pos.Y > w.Cfg.WorldH+20 {
			continue
		}

		hitIndex := -1
		for ei := range w.Enemies {
			if w.Enemies[ei].HP <= 0 {
				continue
			}
			if CirclesHit(b.Pos, w.Cfg.BulletR, w.Enemies[ei].Pos, w.Cfg.EnemyR) {
				hitIndex = ei
				break
			}
		}

		if hitIndex >= 0 {
			w.Enemies[hitIndex].HP--
			events = append(events, proto.EventEnemyHit{Damage: 1})

			// 目标死亡
			if w.Enemies[hitIndex].HP <= 0 {
				if w.Enemies[hitIndex].IsHead {
					// Head死亡：房间结束 + 清场
					w.RoomCleared = true
					w.Enemies = w.Enemies[:0]
					events = append(events, proto.EventEnemyKilled{})
					events = append(events, proto.EventRoomCleared{})
					// 子弹消失
					continue
				}

				// 普通小怪死亡：从slice移除（swap remove）
				last := len(w.Enemies) - 1
				w.Enemies[hitIndex] = w.Enemies[last]
				w.Enemies = w.Enemies[:last]
				events = append(events, proto.EventEnemyKilled{})
			}

			// 子弹消失
			continue
		}

		alive = append(alive, b)
	}
	w.Bullets = alive

	// 5) Any enemy touches player -> damage (i-frames)
	if w.Player.IFrames <= 0 {
		for _, e := range w.Enemies {
			if e.HP <= 0 {
				continue
			}
			if CirclesHit(w.Player.Pos, w.Cfg.PlayerR, e.Pos, w.Cfg.EnemyR) {
				w.Player.HP--
				w.Player.IFrames = w.Cfg.HurtIFrameTicks
				events = append(events, proto.EventPlayerDamaged{Damage: 1, HPLeft: w.Player.HP})
				if w.Player.HP <= 0 {
					w.GameOver = true
					events = append(events, proto.EventGameOver{})
				}
				break
			}
		}
	}

	return events
}

func spawnMinionAround(w *World, rng *rand.Rand, head Enemy) {
	// 简单：在head周围一个小半径随机点
	ang := rng.Float64() * 2 * 3.1415926
	rad := 35 + rng.Float64()*25
	pos := math2.Vec2{
		X: head.Pos.X + math.Cos(ang)*rad,
		Y: head.Pos.Y + math.Sin(ang)*rad,
	}
	// clamp
	pos.X = math2.Clamp(pos.X, w.Cfg.EnemyR, w.Cfg.WorldW-w.Cfg.EnemyR)
	pos.Y = math2.Clamp(pos.Y, w.Cfg.EnemyR, w.Cfg.WorldH-w.Cfg.EnemyR)

	minion := Enemy{
		Pos:    pos,
		HP:     2,
		MaxHP:  2,
		Kind:   EnemyMinionMelee,
		IsHead: false,
	}
	w.Enemies = append(w.Enemies, minion)
}
