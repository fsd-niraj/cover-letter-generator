# Makefile to build and run a Go application with parameters
BINARY ?= main
MAIN   ?= .
ARGS   ?=
GO     ?= go

c ?=
r ?=
l ?=

.PHONY: all build run cover clean

all: build

build:
	$(GO) build -o $(BINARY) $(MAIN)
run: build
	./$(BINARY) $(ARGS)

cover:
	@echo "Generating cover letter."
	$(GO) run $(MAIN) -c "$(c)" -r "$(r)" -l "$(l)"

clean:
	-rm -f $(BINARY)