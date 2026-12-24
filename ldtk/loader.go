package ldtk

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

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

func (l *Level) GetLayer(identifier string) (*Layer, error) {
	for i, layer := range l.Layers {
		if layer.Identifier == identifier {
			return &l.Layers[i], nil
		}
	}
	return nil, fmt.Errorf("layer %s not found", identifier)
}

func GetField[T any](e *Entity, name string) (T, error) {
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

func GetSprite(name string, sprites map[string]*ebiten.Image) (*ebiten.Image, error) {
	spriteObject := sprites[strings.ToLower(name)]
	if spriteObject == nil {
		return nil, fmt.Errorf("missing sprite %q", name)
	}
	return spriteObject, nil
}
