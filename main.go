package main

import (
	"encoding/json"
	"fmt"
	"image/color"
	"log"
	"os"

	"github.com/afajunior/fruit-collector-game/assets"
	"github.com/afajunior/fruit-collector-game/ecs"
	"github.com/afajunior/fruit-collector-game/ldtk"
	"github.com/afajunior/fruit-collector-game/level"
	"github.com/afajunior/fruit-collector-game/systems"
	"github.com/hajimehoshi/ebiten/v2"
)

type Game struct {
	world        *ecs.World
	systems      []ecs.System
	renderer     systems.RenderSystem
	ldtk         *ldtk.Project
	currentLevel int
	screenWidth  int
	screenHeight int
}

func NewGame() (*Game, error) {
	ldtkSchema, err := loadLdtk("phase1.ldtk")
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
		screenWidth:  numCols * cellSize,
		screenHeight: numRows * cellSize,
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

func loadLdtk(file string) (*ldtk.Project, error) {
	content, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	res := ldtk.Project{}
	err = json.Unmarshal(content, &res)
	if err != nil {
		return nil, err
	}

	return &res, nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{0xFF, 0xFB, 0xEB, 0xFF})
	g.renderer.Draw(g.world, screen)
}

func (g *Game) Layout(_, _ int) (int, int) {
	currentLevel := g.ldtk.Levels[g.currentLevel]
	return currentLevel.ScreenWidth, currentLevel.ScreenHeight
}

func (g *Game) Update() error {
	if ebiten.IsKeyPressed(ebiten.KeyEscape) {
		return ebiten.Termination
	}
	for _, s := range g.systems {
		if err := s.Update(g.world); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	g, err := NewGame()
	if err != nil {
		log.Fatal(err)
	}

	err = g.setupLevel()
	if err != nil {
		log.Fatal(err)
	}

	ebiten.SetWindowSize(g.screenWidth*2, g.screenHeight*2)
	ebiten.SetWindowTitle("Fruit Collector")

	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
