package systems

import (
	"github.com/afajunior/fruit-collector-game/ecs"
	"github.com/hajimehoshi/ebiten/v2"
)

type RenderSystem struct {
	CellSize int
}

func (s *RenderSystem) Draw(w *ecs.World, screen *ebiten.Image) {
	entities := w.Query(w.Positions, w.Sprites)

	for _, e := range entities {
		p, _ := w.Positions.Get(e)
		sp, _ := w.Sprites.Get(e)

		opts := &ebiten.DrawImageOptions{}
		dx := float64(p.X * s.CellSize)
		dy := float64(p.Y * s.CellSize)
		opts.GeoM.Translate(dx, dy)

		img := sp.Image
		screen.DrawImage(img, opts)
	}
}
