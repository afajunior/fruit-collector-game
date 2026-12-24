package level

import (
	"fmt"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

func getSprite(name string, sprites map[string]*ebiten.Image) (*ebiten.Image, error) {
	spriteObject := sprites[strings.ToLower(name)]
	if spriteObject == nil {
		return nil, fmt.Errorf("missing sprite %q", name)
	}
	return spriteObject, nil
}
