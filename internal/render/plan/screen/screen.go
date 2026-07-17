// Package screen owns backend-neutral world-to-screen planning and color math.
package screen

import (
	"math"

	"github.com/siredmar/mdcii-engine/internal/geometry/isometric"
	"github.com/siredmar/mdcii-engine/internal/render"
)

// Point is a screen-space coordinate in pixels.
type Point struct {
	X, Y float64
}

// RGBA is a backend-neutral, non-premultiplied color.
type RGBA struct {
	R, G, B, A uint8
}

// WorldToScreen applies the camera's top-left origin and zoom.
func WorldToScreen(camera render.Camera, x, y float64) (screenX, screenY float64) {
	return (x - camera.X) * camera.Zoom, (y - camera.Y) * camera.Zoom
}

// RectVisible reports whether a screen-space rectangle touches the viewport.
func RectVisible(x, y, width, height float64, screenWidth, screenHeight int) bool {
	return x+width >= 0 && y+height >= 0 && x <= float64(screenWidth) && y <= float64(screenHeight)
}

// BuildingAnchor returns the screen-space top-left of a building sprite.
func BuildingAnchor(item render.DrawItem, pivotX, pivotY float64, camera render.Camera) (x, y float64) {
	projection := isometric.Projection{TileWidth: float64(camera.TileWidth), TileHeight: float64(camera.TileHeight)}
	worldX, worldY := projection.Project(item.TileVX, item.TileVY, 0)
	worldX -= pivotX + float64(camera.TileWidth)/2
	worldY += item.DrawOffsetY - pivotY
	return WorldToScreen(camera, worldX, worldY)
}

// TileDiamond returns the top, right, bottom, and left screen-space vertices of
// one map tile under the camera's current rotation.
func TileDiamond(tileX, tileY, mapWidth, mapHeight int, camera render.Camera) [4]Point {
	viewX, viewY := isometric.RotateTile(tileX, tileY, mapWidth, mapHeight, (4-camera.Rotation)%4)
	projection := isometric.Projection{TileWidth: float64(camera.TileWidth), TileHeight: float64(camera.TileHeight)}
	worldX, worldY := projection.Project(viewX, viewY, 0)
	topX, topY := WorldToScreen(camera, worldX, worldY)
	halfWidth := float64(camera.TileWidth) / 2 * camera.Zoom
	halfHeight := float64(camera.TileHeight) / 2 * camera.Zoom
	return [4]Point{
		{X: topX, Y: topY},
		{X: topX + halfWidth, Y: topY + halfHeight},
		{X: topX, Y: topY + 2*halfHeight},
		{X: topX - halfWidth, Y: topY + halfHeight},
	}
}

// MultiplyRGBA multiplies each channel using the same integer rule as backend
// tint operations.
func MultiplyRGBA(base, tint RGBA) RGBA {
	return RGBA{
		R: uint8(uint16(base.R) * uint16(tint.R) / 255),
		G: uint8(uint16(base.G) * uint16(tint.G) / 255),
		B: uint8(uint16(base.B) * uint16(tint.B) / 255),
		A: uint8(uint16(base.A) * uint16(tint.A) / 255),
	}
}

// ShadeRGBA scales RGB while preserving alpha.
func ShadeRGBA(value RGBA, scale float64) RGBA {
	return RGBA{
		R: scaledChannel(value.R, scale),
		G: scaledChannel(value.G, scale),
		B: scaledChannel(value.B, scale),
		A: value.A,
	}
}

// DrawItemRGBA applies a draw item's optional tint followed by its shadow.
func DrawItemRGBA(base RGBA, item render.DrawItem) RGBA {
	value := base
	if item.TintA != 0 {
		value = MultiplyRGBA(value, RGBA{
			R: item.TintR, G: item.TintG, B: item.TintB, A: item.TintA,
		})
	}
	if item.Shadowed {
		value = ShadeRGBA(value, render.RadiusShadowScale)
	}
	return value
}

func scaledChannel(value uint8, scale float64) uint8 {
	scaled := float64(value) * scale
	if math.IsNaN(scaled) || scaled <= 0 {
		return 0
	}
	if scaled >= 255 {
		return 255
	}
	return uint8(scaled)
}
