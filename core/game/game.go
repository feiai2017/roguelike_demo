package game

import (
	"math/rand"
	"time"

	"roguelike_demo/core/proto"
	"roguelike_demo/core/sim"
)

type RoomState int

const (
	StateLobby RoomState = iota
	StateInRoom
	StateRoomCleared
)

type Game struct {
	rng   *rand.Rand
	world sim.World

	state RoomState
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
		state: StateLobby,
	}
	sim.ResetWorld(&g.world, g.rng)
	return g
}

func (g *Game) Reset() {
	g.state = StateLobby
	sim.ResetWorld(&g.world, g.rng)
}

func (g *Game) Step(cmd proto.Cmd) []proto.Event {
	if cmd.Restart {
		g.Reset()
		return nil
	}

	switch g.state {
	case StateLobby:
		// 在大厅按E进入房间
		if cmd.EnterRoom {
			sim.StartSingleRoom(&g.world, g.rng)
			g.state = StateInRoom
		}
		return nil

	case StateInRoom:
		ev := sim.Step(&g.world, g.rng, cmd)
		if g.world.RoomCleared {
			g.state = StateRoomCleared
		}
		return ev

	case StateRoomCleared:
		// 先做最简单：按E回大厅（未来这里接“选下一房间”）
		if cmd.EnterRoom {
			g.state = StateLobby
			// 不重置HP/资源，只清战斗残留即可
			g.world.Bullets = g.world.Bullets[:0]
			g.world.Enemies = g.world.Enemies[:0]
			g.world.RoomCleared = false
		}
		return nil
	}

	return nil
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

		EnemyR: w.Cfg.EnemyR,

		BulletR: w.Cfg.BulletR,

		GameOver: w.GameOver,
	}

	s.State = int(g.state)

	// enemies
	if len(w.Enemies) > 0 {
		s.Enemies = make([]EnemySnap, 0, len(w.Enemies))
		for _, e := range w.Enemies {
			s.Enemies = append(s.Enemies, EnemySnap{
				Pos: e.Pos, HP: e.HP, MaxHP: e.MaxHP, IsHead: e.IsHead,
			})
			if e.IsHead {
				s.HeadHP = e.HP
				s.HeadMaxHP = e.MaxHP
			}
		}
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
