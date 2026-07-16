//go:build !raylib

package raylib

import (
	"errors"

	appcore "github.com/siredmar/mdcii-engine/internal/app"
)

type Options = appcore.Options

func Run(Options) error {
	return errors.New("raylib renderer unavailable: rebuild with -tags raylib")
}
