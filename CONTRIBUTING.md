# `Makefile`

`Makefile` automates the most common development tasks.

## `configure`

Run `make configure` once per checkout. It installs [`make check`](#check) as a pre-commit hook.

## `check`

Run the full local suite: [`make fmt`](#fmt), [`make lint`](#lint), [`make test`](#test), [`make cross-build`](#cross-build), [`make examples`](#examples) and [`make lint-site`](#lint-site).

## `fmt`

Installs [golangci-lint](https://golangci-lint.run/) into `.bin/` if needed and formats Go code.

## `lint`

Installs [golangci-lint](https://golangci-lint.run/) into `.bin/` if needed and runs it with automatic fixes. Both [`fmt`](#fmt) and `lint` can modify files.

## `test`

Run the Go test suite.

## `cross-build`

Vet and compile tests for Windows and Linux without running them.

## `examples`

Build and vet the [runnable examples](#runnable-examples).

## `run-examples`

Run [examples](#examples) interactively with [`run.sh`](#runsh), skipping directories containing `.run-skip`.

## `site-preview`

Installs [Hugo](https://gohugo.io/) into `.bin/` if needed and serves the site locally.

## `lint-site`

Builds the site with [Hugo](https://gohugo.io/) and checks internal links with [htmltest](https://github.com/wjdp/htmltest). Installs both into `.bin/` if needed.

## `godoc`

Build and run [godoc](https://pkg.go.dev/golang.org/x/tools/cmd/godoc) with `go run` to serve documentation at localhost:6060.

## Build targets

`make site/examples` copies example source into the site build directory. `make site/public/` builds [the site](site/) with [Hugo](https://gohugo.io/), installed into `.bin/` if needed. `make examples/README.md` regenerates the examples GIF index.

Recording downloads checksum-verified [asciinema](https://github.com/asciinema/asciinema) and [agg](https://github.com/asciinema/agg) binaries into `.bin/` if needed, for Apple Silicon macOS.

# runnable `examples/`

Give each public API a concise, self-contained runnable example and document it on the [site](site/README.md). Edit originals in `examples/`, as `site/examples/` is generated.

## `run.sh`

From `examples/`, run `./run.sh [--ci] [dir ...]` to run selected examples or all examples. `--ci` uses non-interactive defaults.

## `index.sh`

Run `./index.sh` from `examples/` to regenerate the GIF index in `examples/README.md` and the showcase in `site/content/showcase.md`.

## `record.sh`

Run `record.sh` from an example directory to record its demo with [asciinema](https://github.com/asciinema/asciinema) and [agg](https://github.com/asciinema/agg) into `site/static/demos/`. Set `TUI_RECORD_SIZE` to override the default 80x24 terminal.
Recordings use a true-color terminal profile.

Place an empty `.noanimate` file in an example directory or a parent directory under `examples/` to render only the final frame of its recordings. The output remains a GIF.

Use `.animate` in a nearer directory to override `.noanimate`. The closest marker wins, and `.animate` wins if both markers are in the same directory.

## `update.sh`

From `examples/`, run `./update.sh <example-path>` to run [`record.sh`](#recordsh) and [`index.sh`](#indexsh) for an example.
