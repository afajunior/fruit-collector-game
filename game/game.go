package game

import (
	"image/color"

	"github.com/afajunior/fruit-collector-game/ecs"
	"github.com/afajunior/fruit-collector-game/ldtk"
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
	sprites      map[string]*ebiten.Image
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
