export CGO_ENABLED := "0"
goflags := "-v -trimpath"

build:
    @echo 'Building...'
    go build {{ goflags }} -o dist/solaredge-exporter github.com/matthewpi/solaredge-exporter
    @echo 'Finished building!'

test:
    @echo 'Running tests...'
    go test {{ goflags }} ./...

run:
	go run {{ goflags }} ./...

fmt:
	#!/bin/sh
	if [ -x "$(command -v nix)" ]; then
		nix fmt
		exit 0
	fi

	if [ -x "$(command -v gofumpt)" ]; then gofumpt -extra -w .; fi
