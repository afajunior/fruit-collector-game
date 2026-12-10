package main

import (
	"encoding/json"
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

var ebitenSprites map[string]*ebiten.Image = make(map[string]*ebiten.Image)

type Game struct {
	world        *ecs.World
	systems      []ecs.System
	renderer     systems.RenderSystem
	ldtk         *ldtk.Project
	currentLevel int
	screenWidth  int
	screenHeight int
}

func NewGame() *Game {
	ldtkSchema := loadLdtk("phase1.ldtk")
	currentLevel := ldtkSchema.Levels[0]
	collisionsLayer, err := currentLevel.GetLayer(level.COLLISIONS)
	if err != nil {
		panic(err)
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
	if err != nil {
		log.Fatal(err)
	}
	g.setupLevel()
	return g
}

func (g *Game) setupLevel() {
	w := g.world
	currentLevel := g.ldtk.Levels[g.currentLevel]
	for _, layer := range currentLevel.Layers {
		layer.SpawnCollisions(w)
		err := layer.SpawnEntities(w)
		if err != nil {
			panic(err)
		}
	}
}

func loadLdtk(file string) *ldtk.Project {
	content, err := os.ReadFile(file)
	if err != nil {
		panic(err)
	}
	res := ldtk.Project{}
	err = json.Unmarshal(content, &res)
	if err != nil {
		panic(err)
	}

	return &res
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{0xFF, 0xFB, 0xEB, 0xFF})
	g.renderer.Draw(g.world, screen, ebitenSprites)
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
	g := NewGame()
	ebiten.SetWindowSize(g.screenWidth*2, g.screenHeight*2)
	ebiten.SetWindowTitle("Fruit Collector")

	sprites, err := assets.LoadSprites()
	if err != nil {
		log.Fatal("Unable to load sprites")
	}

	for k, v := range sprites {
		ebitenSprites[k] = ebiten.NewImageFromImage(v)
	}

	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
