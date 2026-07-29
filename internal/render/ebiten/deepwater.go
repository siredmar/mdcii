//go:build (!raylib || allrenderers) && !headless

package ebiten

import (
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/siredmar/mdcii-engine/internal/asset/atlas"
	"github.com/siredmar/mdcii-engine/internal/render"
	"github.com/siredmar/mdcii-engine/internal/render/plan/deepwater"
)

type deepWaterRenderer struct {
	frames   []*ebiten.Image
	vertices []ebiten.Vertex
	indices  []uint16
	options  ebiten.DrawTrianglesOptions
	started  time.Time
}

func newDeepWaterRenderer(atlasObj *atlas.TextureAtlas) *deepWaterRenderer {
	patternFrames := deepwater.AtlasFrames(atlasObj)
	frames := make([]*ebiten.Image, len(patternFrames))
	for index, frame := range patternFrames {
		frames[index] = ebiten.NewImageFromImage(frame)
	}
	return &deepWaterRenderer{
		frames:   frames,
		vertices: make([]ebiten.Vertex, 4),
		indices:  []uint16{0, 1, 2, 1, 3, 2},
		options: ebiten.DrawTrianglesOptions{
			Address: ebiten.AddressRepeat,
			Filter:  ebiten.FilterNearest,
		},
		started: time.Now(),
	}
}

func (d *deepWaterRenderer) draw(target *ebiten.Image, cam render.Camera) {
	if d == nil || target == nil || len(d.frames) == 0 || cam.Zoom <= 0 || cam.ScreenW <= 0 || cam.ScreenH <= 0 {
		return
	}
	frame := d.frames[deepwater.FrameIndex(time.Since(d.started), len(d.frames))]
	width, height := frame.Bounds().Dx(), frame.Bounds().Dy()
	source := deepwater.ViewSource(cam.X, cam.Y, cam.Zoom, cam.ScreenW, cam.ScreenH, width, height)

	d.vertices[0] = deepWaterVertex(0, 0, source.X, source.Y)
	d.vertices[1] = deepWaterVertex(float64(cam.ScreenW), 0, source.X+source.Width, source.Y)
	d.vertices[2] = deepWaterVertex(0, float64(cam.ScreenH), source.X, source.Y+source.Height)
	d.vertices[3] = deepWaterVertex(float64(cam.ScreenW), float64(cam.ScreenH), source.X+source.Width, source.Y+source.Height)
	target.DrawTriangles(d.vertices, d.indices, frame, &d.options)
}

func deepWaterVertex(dstX, dstY, srcX, srcY float64) ebiten.Vertex {
	return ebiten.Vertex{
		DstX:   float32(dstX),
		DstY:   float32(dstY),
		SrcX:   float32(srcX),
		SrcY:   float32(srcY),
		ColorR: 1,
		ColorG: 1,
		ColorB: 1,
		ColorA: 1,
	}
}
