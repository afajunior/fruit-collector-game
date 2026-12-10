package systems

import (
	"github.com/afajunior/fruit-collector-game/ecs"
	"github.com/hajimehoshi/ebiten/v2"
)

type RenderSystem struct {
	CellSize int
}

func (s *RenderSystem) Draw(w *ecs.World, screen *ebiten.Image, sprites map[string]*ebiten.Image) {
	entities := w.Query(w.Positions)

	s.drawPlayers(w, sprites["farmer_idle"], screen)

	for _, e := range entities {
		p, _ := w.Positions.Get(e)
		c, _ := w.Collectables.Get(e)

		if c == nil || !c.Enabled {
			continue
		}

		img := sprites[c.Type]
		opts := &ebiten.DrawImageOptions{}
		dx := float64(p.X * s.CellSize)
		dy := float64(p.Y * s.CellSize)
		opts.GeoM.Translate(dx, dy)
		screen.DrawImage(img, opts)
	}
}

func (s *RenderSystem) drawPlayers(w *ecs.World, img *ebiten.Image, screen *ebiten.Image) {
	players := w.Query(w.Players, w.Positions)
	for _, e := range players {
		p, _ := w.Positions.Get(e)
		opts := &ebiten.DrawImageOptions{}
		dx := float64(p.X * s.CellSize)
		dy := float64(p.Y * s.CellSize)
		opts.GeoM.Translate(dx, dy)
		screen.DrawImage(img, opts)
	}
}
