.PHONY: build install test vet

tags := $(shell cat grammar.tags)

build install:
	@go $@ -tags "$(tags)" -ldflags="-s -w" .

test vet:
	@go $@ -tags "$(tags)" ./...
