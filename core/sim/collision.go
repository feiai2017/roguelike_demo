package sim

import "roguelike_demo/pkg/math2"

func CirclesHit(a math2.Vec2, ar float64, b math2.Vec2, br float64) bool {
	dx := a.X - b.X
	dy := a.Y - b.Y
	r := ar + br
	return dx*dx+dy*dy <= r*r
}
