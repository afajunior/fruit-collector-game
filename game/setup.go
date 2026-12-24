package game

import (
	"fmt"
	"log"

	"github.com/afajunior/fruit-collector-game/assets"
	"github.com/afajunior/fruit-collector-game/ecs"
	"github.com/afajunior/fruit-collector-game/ldtk"
	"github.com/afajunior/fruit-collector-game/level"
	"github.com/afajunior/fruit-collector-game/systems"
	"github.com/hajimehoshi/ebiten/v2"
)

func NewGame() (*Game, error) {
	ldtkSchema, err := ldtk.LoadLdtk("phase1.ldtk")
	if err != nil {
		return nil, err
	}

	currentLevel := ldtkSchema.Levels[0]
	collisionsLayer, err := currentLevel.GetLayer(level.COLLISIONS)
	if err != nil {
		return nil, err
	}

	numCols := collisionsLayer.Width
	numRows := collisionsLayer.Height
	cellSize := collisionsLayer.GridSize
	g := &Game{
		world: ecs.NewWorld(),
		systems: []ecs.System{
			&systems.InputSystem{},
			&systems.MovementSystem{Cols: numCols, Rows: numRows},
			&systems.CollisionSystem{},
		},
		renderer: systems.RenderSystem{
			CellSize: cellSize,
		},
		ldtk:         ldtkSchema,
		currentLevel: 0,
		ScreenWidth:  numCols * cellSize,
		ScreenHeight: numRows * cellSize,
	}
	err = g.setupLevel()
	if err != nil {
		log.Fatal(err)
	}
	return g, nil
}

func (g *Game) setupLevel() error {
	sprites, err := assets.LoadSprites()
	if err != nil {
		return err
	}

	ebitenSprites := make(map[string]*ebiten.Image)
	for k, v := range sprites {
		ebitenSprites[k] = ebiten.NewImageFromImage(v)
	}

	w := g.world
	if len(g.ldtk.Levels) <= g.currentLevel {
		return fmt.Errorf("invalid level")
	}
	currentLevel := g.ldtk.Levels[g.currentLevel]
	for _, layer := range currentLevel.Layers {
		err := level.SpawnObstacles(&layer, w, ebitenSprites)
		if err != nil {
			return err
		}
		err = level.SpawnEntities(&layer, w, ebitenSprites)
		if err != nil {
			return err
		}
	}
	return nil
}
