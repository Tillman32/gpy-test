GPY := ../go-package-yourself/gpy

.PHONY: test build gpy-build gpy-package gpy-workflow gpy-all

test:
	go test ./...

build:
	go build ./...

gpy-build:
	cd ../go-package-yourself && go build -o gpy ./cmd/gpy

gpy-package: gpy-build
	$(GPY) package

gpy-workflow: gpy-build
	$(GPY) workflow --sync

gpy-all: gpy-package gpy-workflow
