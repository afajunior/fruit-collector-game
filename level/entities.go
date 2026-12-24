package level

import (
	"fmt"

	"github.com/afajunior/fruit-collector-game/ecs"
	"github.com/afajunior/fruit-collector-game/ldtk"
	"github.com/hajimehoshi/ebiten/v2"
)

func SpawnEntities(l *ldtk.Layer, w *ecs.World, sprites map[string]*ebiten.Image) error {
	if l.Identifier != ENTITIES {
		return nil
	}
	for _, ent := range l.Entities {
		position, err := ent.GetPosition(l.GridSize)
		if err != nil {
			return err
		}

		e := w.NewEntity()
		w.Positions.Add(e, ecs.Position{X: position[0], Y: position[1]})

		switch ent.Identifier {
		case PLAYER:
			w.Players.Add(e, ecs.Player{})
			w.Velocities.Add(e, ecs.Velocity{})
			farmerSprite, err := ldtk.GetSprite(FARMER_SPRITE, sprites)
			if err != nil {
				return err
			}
			w.Sprites.Add(e, ecs.Sprite{Image: farmerSprite})
		case FRUIT:
			points, err := ldtk.GetField[int](&ent, POINTS)

			if err != nil {
				return err
			}
			if points < 1 {
				err = fmt.Errorf("invalid fruit point: %d", points)
				return err
			}

			fruitType, err := ldtk.GetField[string](&ent, TYPE)
			if err != nil {
				return err
			}

			fruitSprite, err := ldtk.GetSprite(fruitType, sprites)
			if err != nil {
				return err
			}

			w.Collectables.Add(e, ecs.Collectable{Points: points})
			w.Sprites.Add(e, ecs.Sprite{Image: fruitSprite})
		}
	}
	return nil
}
