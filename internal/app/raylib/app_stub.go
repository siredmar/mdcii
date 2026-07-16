//go:build !raylib

package raylib

import (
	"errors"
	"time"

	assetmodel "github.com/siredmar/mdcii-engine/internal/asset"
)

type Options struct {
	OriginalGameDir        string
	OriginalSave           string
	DebugInfiniteResources bool
	Tileset                assetmodel.Tileset
	CPUProfile             string
	CPUProfileDelay        time.Duration
}

func Run(Options) error {
	return errors.New("raylib renderer unavailable: rebuild with -tags raylib")
}
