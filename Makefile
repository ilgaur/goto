MODULE := ./cmd/goto
BUILD_DIR := bin
BIN_NAME := goto

GOENV_GOBIN := $(shell go env GOBIN)
GOENV_GOPATH := $(firstword $(subst :, ,$(shell go env GOPATH)))

ifeq ($(GOENV_GOBIN),)
BIN_DIR := $(GOENV_GOPATH)/bin
else
BIN_DIR := $(GOENV_GOBIN)
endif

BIN_PATH := $(BIN_DIR)/$(BIN_NAME)

.PHONY: build install test clean help default

default: help

build:
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BIN_NAME) $(MODULE)
	@printf 'Built %s/%s\n' $(BUILD_DIR) $(BIN_NAME)

install:
	go install $(MODULE)
	@printf '\nInstalled %s\n' $(BIN_PATH)
	@printf 'Ensure %s is on your PATH.\n' $(BIN_DIR)
	@printf 'Add this to your shell config if needed:\n'
	@printf '  export PATH="%s:$$PATH"\n\n' $(BIN_DIR)
	@printf '\nShell function (add to your shell config):\n\n'
	@$(BIN_PATH) init

test:
	GOCACHE=$$(mktemp -d) go test ./...

clean:
	rm -rf $(BUILD_DIR)

help:
	@printf 'Targets:\n'
	@printf '  make build   # build ./cmd/goto into %s\n' $(BUILD_DIR)
	@printf '  make install # go install and print shell function\n'
	@printf '  make test    # run go test ./...\n'
	@printf '  make clean   # remove %s\n' $(BUILD_DIR)
