package sim

type Config struct {
	WorldW float64
	WorldH float64

	PlayerR     float64
	EnemyR      float64
	BulletR     float64
	PlayerSpeed float64
	EnemySpeed  float64
	BulletSpeed float64

	FireIntervalTicks int
	HurtIFrameTicks   int
	BulletTTLTicks    int

	PlayerHP int
	EnemyHP  int
}
