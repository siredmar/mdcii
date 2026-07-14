//go:build !rgfw

package raylibapp

import (
	"errors"
	"time"

	"github.com/siredmar/mdcii-engine/internal/core"
)

type Options struct {
	OriginalGameDir        string
	OriginalSave           string
	DebugInfiniteResources bool
	Tileset                core.Tileset
	CPUProfile             string
	CPUProfileDelay        time.Duration
}

func Run(Options) error {
	return errors.New("raylib renderer unavailable: rebuild with -tags rgfw")
}
