# mdcii

An Anno 1602-oriented city-building engine and tooling in Go.

## Repository layout

- `cmd/` contains thin executable entry points.
- `internal/app/` owns the renderer-neutral application lifecycle, input, and frame model; concrete Ebiten, Raylib, and headless adapters live in child packages.
- `internal/game/` contains simulation state and parent system contracts. The shipping movement tick is concrete child behavior; shipping operations, production, animation, and logistics remain transitional while their state is extracted.
- `internal/render/` and `internal/ui/` contain backend-neutral models with concrete Ebiten and Raylib children.
- `internal/world/` owns the map model, generation, minimap, persistence adapters, and rotation.
- `internal/asset/` owns atlas data and concrete asset sources.
- `internal/anno1602/` contains original-game format parsers and file resolution.

Parent contract packages do not import their concrete child implementations. Runtime composition belongs in `internal/app/*` and selection belongs in `cmd/*`.

## Commands

```sh
go run ./cmd/mdcii
go run -tags raylib ./cmd/mdcii
go run ./cmd/mdcii-validate -anno-dir /path/to/anno1602 -gam /path/to/save.gam
```

## Validation

```sh
go test ./...
go test -tags raylib ./...
go vet ./...
```

The Go module remains `github.com/siredmar/mdcii-engine` for compatibility; changing it is a separate public import-path migration.
