package ecs

type Player struct {
	Points int
}
type Position struct {
	X, Y int
}
type Velocity struct {
	DX, DY int
}
type Collectable struct {
	Points  int
	Enabled bool
	Type    string
}
type Obstacle struct {
}
