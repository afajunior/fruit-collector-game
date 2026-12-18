package ldtk

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/afajunior/fruit-collector-game/ecs"
	"github.com/afajunior/fruit-collector-game/level"
	"github.com/hajimehoshi/ebiten/v2"
)

type Entity struct {
	Identifier string         `json:"__identifier"`
	Px         []int          `json:"px"`
	Fields     []EntityFields `json:"fieldInstances"`
}

type EntityFields struct {
	Identifier string          `json:"__identifier"`
	Type       string          `json:"__type"`
	Value      json.RawMessage `json:"__value"`
}

type Layer struct {
	Identifier string   `json:"__identifier"`
	Type       string   `json:"__type"`
	GridSize   int      `json:"__gridSize"`
	Entities   []Entity `json:"entityInstances"`
	Width      int      `json:"__cWid"`
	Height     int      `json:"__cHei"`
	GridCsv    []int    `json:"intGridCsv"`
}

type Level struct {
	Identifier   string  `json:"identifier"`
	Layers       []Layer `json:"layerInstances"`
	ScreenWidth  int     `json:"pxWid"`
	ScreenHeight int     `json:"pxHei"`
}

type Project struct {
	Levels []Level `json:"levels"`
}

func (e *Entity) GetPosition(gridSize int) ([2]int, error) {
	if len(e.Px) != 2 {
		return [2]int{}, errors.New("invalid px size")
	}
	if gridSize <= 0 {
		return [2]int{}, errors.New("invalid grid size")
	}
	return [2]int{e.Px[0] / gridSize, e.Px[1] / gridSize}, nil
}

func (l *Layer) SpawnCollisions(w *ecs.World, sprites map[string]*ebiten.Image) error {
	if l.Identifier != level.COLLISIONS {
		return nil
	}
	rockSprite, err := getSprite(level.ROCK_SPRITE, sprites)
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

func (l *Layer) SpawnEntities(w *ecs.World, sprites map[string]*ebiten.Image) error {
	if l.Identifier != level.ENTITIES {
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
		case level.PLAYER:
			w.Players.Add(e, ecs.Player{})
			w.Velocities.Add(e, ecs.Velocity{})
			farmerSprite, err := getSprite(level.FARMER_SPRITE, sprites)
			if err != nil {
				return err
			}
			w.Sprites.Add(e, ecs.Sprite{Image: farmerSprite})
		case level.FRUIT:
			points, err := getField[int](&ent, level.POINTS)

			if err != nil {
				return err
			}
			if points < 1 {
				err = fmt.Errorf("invalid fruit point: %d", points)
				return err
			}

			fruitType, err := getField[string](&ent, level.TYPE)
			if err != nil {
				return err
			}

			fruitSprite, err := getSprite(fruitType, sprites)
			if err != nil {
				return err
			}

			w.Collectables.Add(e, ecs.Collectable{Points: points})
			w.Sprites.Add(e, ecs.Sprite{Image: fruitSprite})
		}
	}
	return nil
}

func (l *Level) GetLayer(identifier string) (*Layer, error) {
	for i, layer := range l.Layers {
		if layer.Identifier == identifier {
			return &l.Layers[i], nil
		}
	}
	return nil, fmt.Errorf("layer %s not found", identifier)
}

func getField[T any](e *Entity, name string) (T, error) {
	var zero T
	for _, f := range e.Fields {
		if f.Identifier == name {
			var v T
			err := json.Unmarshal(f.Value, &v)
			if err != nil {
				return zero, err
			}
			return v, nil
		}
	}
	err := fmt.Errorf("field %s not found", name)
	return zero, err
}

func getSprite(name string, sprites map[string]*ebiten.Image) (*ebiten.Image, error) {
	spriteObject := sprites[strings.ToLower(name)]
	if spriteObject == nil {
		return nil, fmt.Errorf("missing sprite %q", name)
	}
	return spriteObject, nil
}
