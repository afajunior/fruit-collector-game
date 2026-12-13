package ecs

import "github.com/hajimehoshi/ebiten/v2"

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
type Sprite struct {
	Image *ebiten.Image
}
type Obstacle struct {
}
