package systems

import (
	"github.com/afajunior/fruit-collector-game/ecs"
)

type CollisionSystem struct{}

func (s *CollisionSystem) Update(w *ecs.World) error {
	players := w.Query(w.Players, w.Positions)
	collectables := w.Query(w.Collectables, w.Positions)
	for _, p := range players {
		for _, c := range collectables {
			if checkCollision(p, c, w) {
				player, _ := w.Players.Get(p)
				fruit, _ := w.Collectables.Get(c)

				player.Points += fruit.Points

				w.Positions.Del(c)
				w.Sprites.Del(c)
				w.Collectables.Del(c)
			}
		}
	}
	return nil
}

func checkCollision(e1 ecs.Entity, e2 ecs.Entity, w *ecs.World) bool {
	e1Pos, _ := w.Positions.Get(e1)
	e2Pos, _ := w.Positions.Get(e2)

	return e1Pos.X == e2Pos.X && e1Pos.Y == e2Pos.Y
}
