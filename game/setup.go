package game

import (
	"fmt"

	"github.com/afajunior/fruit-collector-game/assets"
	"github.com/afajunior/fruit-collector-game/ecs"
	"github.com/afajunior/fruit-collector-game/ldtk"
	"github.com/afajunior/fruit-collector-game/level"
	"github.com/afajunior/fruit-collector-game/systems"
	"github.com/hajimehoshi/ebiten/v2"
)

var sprites map[string]*ebiten.Image

func NewGame() (*Game, error) {
	ldtkSchema, err := ldtk.LoadLdtk("phase1.ldtk")
	if err != nil {
		return nil, err
	}

	if len(ldtkSchema.Levels) == 0 {
		return nil, fmt.Errorf("no level defined")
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
		screenWidth:  numCols * cellSize,
		screenHeight: numRows * cellSize,
	}
	err = g.setupLevel()
	if err != nil {
		return nil, err
	}
	return g, nil
}

func (g *Game) SetupWindow() {
	ebiten.SetWindowSize(g.screenWidth*2, g.screenHeight*2)
	ebiten.SetWindowTitle("Fruit Collector")
}

func (g *Game) setupLevel() error {
	if sprites == nil {
		rawSprites, err := assets.LoadSprites()
		if err != nil {
			return err
		}
		sprites = make(map[string]*ebiten.Image)
		for k, v := range rawSprites {
			sprites[k] = ebiten.NewImageFromImage(v)
		}
	}

	w := g.world
	if len(g.ldtk.Levels) <= g.currentLevel {
		return fmt.Errorf("invalid level")
	}
	currentLevel := g.ldtk.Levels[g.currentLevel]
	for _, layer := range currentLevel.Layers {
		err := level.SpawnObstacles(&layer, w, sprites)
		if err != nil {
			return err
		}
		err = level.SpawnEntities(&layer, w, sprites)
		if err != nil {
			return err
		}
	}
	return nil
}
