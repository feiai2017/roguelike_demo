package game

import (
	"math/rand"
	"time"

	"roguelike_demo/core/proto"
	"roguelike_demo/core/sim"
)

type Game struct {
	rng   *rand.Rand
	world sim.World
}

func DefaultGameConfig() sim.Config {
	return sim.Config{
		WorldW: 960,
		WorldH: 540,

		PlayerR: 14,
		EnemyR:  16,
		BulletR: 4,

		PlayerSpeed: 3.2,
		EnemySpeed:  1.7,
		BulletSpeed: 8.5,

		FireIntervalTicks: 7,
		HurtIFrameTicks:   30,
		BulletTTLTicks:    120,

		PlayerHP: 5,
		EnemyHP:  3,
	}
}

func New(cfg sim.Config) *Game {
	g := &Game{
		rng: rand.New(rand.NewSource(time.Now().UnixNano())),
		world: sim.World{
			Cfg: cfg,
		},
	}
	sim.ResetWorld(&g.world, g.rng)
	return g
}

func (g *Game) Reset() {
	sim.ResetWorld(&g.world, g.rng)
}

func (g *Game) Step(cmd proto.Cmd) []proto.Event {
	if cmd.Restart {
		g.Reset()
		return []proto.Event{}
	}
	return sim.Step(&g.world, g.rng, cmd)
}

func (g *Game) Snapshot() Snapshot {
	w := &g.world
	s := Snapshot{
		Tick:   w.Tick,
		WorldW: w.Cfg.WorldW,
		WorldH: w.Cfg.WorldH,

		PlayerPos: w.Player.Pos,
		PlayerHP:  w.Player.HP,
		PlayerR:   w.Cfg.PlayerR,
		IFrames:   w.Player.IFrames,

		EnemyPos: w.Enemy.Pos,
		EnemyHP:  w.Enemy.HP,
		EnemyR:   w.Cfg.EnemyR,

		BulletR: w.Cfg.BulletR,

		GameOver: w.GameOver,
	}

	// copy bullets snapshot (positions only for now)
	if len(w.Bullets) > 0 {
		s.Bullets = make([]BulletSnap, 0, len(w.Bullets))
		for _, b := range w.Bullets {
			s.Bullets = append(s.Bullets, BulletSnap{Pos: b.Pos})
		}
	}

	return s
}
