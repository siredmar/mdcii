package plan

import assetmodel "github.com/siredmar/mdcii-engine/internal/asset"

const SpriteCullMargin = 384
const TerrainCullMargin = 0

func RotatedMapSize(mapW, mapH, rotation int) (int, int) {
	if rotation%2 == 0 {
		return mapW, mapH
	}
	return mapH, mapW
}

func VisibleViewTileRange(camX, camY, zoom float64, viewW, viewH, screenW, screenH int) (int, int, int, int) {
	return VisibleViewTileRangeWithMargin(camX, camY, zoom, viewW, viewH, screenW, screenH, 512)
}

func VisibleViewTileRangeWithMargin(camX, camY, zoom float64, viewW, viewH, screenW, screenH int, margin float64) (int, int, int, int) {
	worldLeft := camX - margin
	worldTop := camY - margin
	worldRight := camX + float64(screenW)/zoom + margin
	worldBottom := camY + float64(screenH)/zoom + margin

	corners := [][2]float64{
		{worldLeft, worldTop},
		{worldRight, worldTop},
		{worldLeft, worldBottom},
		{worldRight, worldBottom},
	}
	minVX, maxVX := viewW, -1
	minVY, maxVY := viewH, -1
	for _, corner := range corners {
		vx, vy := screenToTile(corner[0], corner[1])
		if vx < minVX {
			minVX = vx
		}
		if vx > maxVX {
			maxVX = vx
		}
		if vy < minVY {
			minVY = vy
		}
		if vy > maxVY {
			maxVY = vy
		}
	}

	pad := 8
	minVX = max(0, minVX-pad)
	maxVX = min(viewW-1, maxVX+pad)
	minVY = max(0, minVY-pad)
	maxVY = min(viewH-1, maxVY+pad)
	return minVX, maxVX, minVY, maxVY
}

func screenToTile(sx, sy float64) (int, int) {
	sy -= float64(assetmodel.TileHeight) / 2
	fx := sx/float64(assetmodel.TileWidth) + sy/float64(assetmodel.TileHeight)
	fy := sy/float64(assetmodel.TileHeight) - sx/float64(assetmodel.TileWidth)
	return roundDown(fx + 0.5), roundDown(fy + 0.5)
}

func roundDown(value float64) int {
	integer := int(value)
	if value < 0 && value != float64(integer) {
		integer--
	}
	return integer
}

func ViewTileToMapTile(vx, vy, mapW, mapH, rotation int) (int, int) {
	switch rotation % 4 {
	case 1:
		return vy, mapH - 1 - vx
	case 2:
		return mapW - 1 - vx, mapH - 1 - vy
	case 3:
		return mapW - 1 - vy, vx
	default:
		return vx, vy
	}
}

func AnchorNearScreen(drawX, drawY, zoom float64, screenW, screenH int) bool {
	margin := SpriteCullMargin * zoom
	return drawX >= -margin && drawX <= float64(screenW)+margin &&
		drawY >= -margin && drawY <= float64(screenH)+margin
}

func SpriteIntersectsScreen(drawX, drawY, anchorX, anchorY float64, imgW, imgH int, zoom float64, screenW, screenH int) bool {
	left := drawX - (anchorX+float64(assetmodel.TileWidth)/2)*zoom
	top := drawY - anchorY*zoom
	right := left + float64(imgW)*zoom
	bottom := top + float64(imgH)*zoom
	return right >= 0 && bottom >= 0 && left <= float64(screenW) && top <= float64(screenH)
}
