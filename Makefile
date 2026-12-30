BINARY := tflint-ruleset-openai
PLUGIN_DIR := $(HOME)/.tflint.d/plugins

.PHONY: default build test e2e lint install

default: build

build:
	go build -o $(BINARY)

test:
	go test ./...

e2e:
	go test -count=1 -tags e2e ./integration

lint:
	golangci-lint run

install: build
	mkdir -p $(PLUGIN_DIR)
	mv $(BINARY) $(PLUGIN_DIR)
