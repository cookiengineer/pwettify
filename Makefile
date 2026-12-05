GO     ?= go
BINARY := pwettify
CMD    := ./cmds/pwettify

.PHONY: all build test vet fmt clean

all: build test

build:
	$(GO) build -o $(BINARY) $(CMD)

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

fmt:
	$(GO) fmt ./...

clean:
	rm -f $(BINARY)
