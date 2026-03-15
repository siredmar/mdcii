package iso

import "github.com/hajimehoshi/ebiten/v2"

type IsoSprite struct {
	Images  [4]*ebiten.Image // One per rotation direction
	Width   int              // In tiles
	Height  int              // In tiles
	OffsetY float64          // Pixel offset for tall buildings
}
