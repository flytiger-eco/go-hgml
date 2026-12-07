# Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
# SPDX-License-Identifier: Apache-2.0

GO ?= go
export CGO_ENABLED = 1

.PHONY: all build vet test lint fmt clean

all: build vet test

build:
	$(GO) build ./...

vet:
	$(GO) vet ./...

test:
	$(GO) test -race -count=1 ./...

lint:
	golangci-lint run ./...

fmt:
	$(GO) fmt ./...

clean:
	$(GO) clean
