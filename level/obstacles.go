package level

import (
	"github.com/afajunior/fruit-collector-game/ecs"
	"github.com/afajunior/fruit-collector-game/ldtk"
	"github.com/hajimehoshi/ebiten/v2"
)

func SpawnObstacles(l *ldtk.Layer, w *ecs.World, sprites map[string]*ebiten.Image) error {
	if l.Identifier != COLLISIONS {
		return nil
	}
	rockSprite, err := ldtk.GetSprite(ROCK_SPRITE, sprites)
	if err != nil {
		return err
	}
	for i, v := range l.GridCsv {
		if v == 0 {
			continue
		}
		e := w.NewEntity()
		w.Obstacles.Add(e, ecs.Obstacle{})
		w.Positions.Add(e, ecs.Position{X: i % l.Width, Y: i / l.Width})
		w.Sprites.Add(e, ecs.Sprite{Image: rockSprite})
	}
	return nil
}
