package proto

type Event interface {
	isEvent()
}

type EventShotFired struct{}

func (EventShotFired) isEvent() {}

type EventEnemyHit struct{ Damage int }

func (EventEnemyHit) isEvent() {}

type EventEnemyKilled struct{}

func (EventEnemyKilled) isEvent() {}

type EventEnemySpawned struct{}

func (EventEnemySpawned) isEvent() {}

type EventPlayerDamaged struct {
	Damage int
	HPLeft int
}

func (EventPlayerDamaged) isEvent() {}

type EventGameOver struct{}

func (EventGameOver) isEvent() {}

type EventRoomCleared struct{}

func (EventRoomCleared) isEvent() {}
