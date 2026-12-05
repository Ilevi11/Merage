package main

import (
	"errors"
	"fmt"
	"image"
	"log"

	"github.com/Spelunkern/Shaiya-GX/internal/app"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
)

type clientGraphics interface {
	draw(*app.App, int, int, bool) (image.Image, error)
	drain()
	close()
}

// Only the startup path is retried. A graphics failure once a session is
// running is reported instead of opening a new client and discarding it.
type graphicsStartupError struct{ error }

func (e graphicsStartupError) Unwrap() error { return e.error }

func tryClientRenderer(preference platform.RendererPreference, run func(platform.RendererPreference) error) error {
	if preference != platform.RendererAuto {
		return run(preference)
	}
	var failures []error
	for _, api := range platform.RendererChoices()[1:] {
		if len(failures) != 0 {
			log.Printf("%v. Trying %s.", failures[len(failures)-1], api.Label())
		}
		err := run(api)
		if err == nil {
			return nil
		}
		failures = append(failures, fmt.Errorf("%s: %w", api.Label(), err))
		var startup graphicsStartupError
		if !errors.As(err, &startup) {
			break
		}
	}
	return errors.Join(failures...)
}
