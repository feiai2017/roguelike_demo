package sim

import (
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

	w.Enemy = Enemy{
		Pos: math2.Vec2{x, y},
		HP:  w.Cfg.EnemyHP,
	}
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

	// 3) Enemy chase
	toPlayer := w.Player.Pos.Sub(w.Enemy.Pos).Norm()
	w.Enemy.Pos = w.Enemy.Pos.Add(toPlayer.Mul(w.Cfg.EnemySpeed))

	// 4) Bullets update & hit
	alive := w.Bullets[:0]
	for i := range w.Bullets {
		b := w.Bullets[i]
		b.Pos = b.Pos.Add(b.Vel)
		b.TTL--

		// out or expired
		if b.TTL <= 0 || b.Pos.X < -20 || b.Pos.X > w.Cfg.WorldW+20 || b.Pos.Y < -20 || b.Pos.Y > w.Cfg.WorldH+20 {
			continue
		}

		// hit enemy
		if CirclesHit(b.Pos, w.Cfg.BulletR, w.Enemy.Pos, w.Cfg.EnemyR) {
			w.Enemy.HP--
			events = append(events, proto.EventEnemyHit{Damage: 1})

			if w.Enemy.HP <= 0 {
				events = append(events, proto.EventEnemyKilled{})
				SpawnEnemy(w, rng)
				events = append(events, proto.EventEnemySpawned{})
			}
			continue // bullet consumed
		}

		alive = append(alive, b)
	}
	w.Bullets = alive

	// 5) Enemy touches player -> damage (i-frames)
	if CirclesHit(w.Player.Pos, w.Cfg.PlayerR, w.Enemy.Pos, w.Cfg.EnemyR) && w.Player.IFrames <= 0 {
		w.Player.HP--
		w.Player.IFrames = w.Cfg.HurtIFrameTicks
		events = append(events, proto.EventPlayerDamaged{Damage: 1, HPLeft: w.Player.HP})

		if w.Player.HP <= 0 {
			w.GameOver = true
			events = append(events, proto.EventGameOver{})
		}
	}

	return events
}
