# Makefile to build and run a Go application with parameters
BINARY ?= main
MAIN   ?= .
ARGS   ?=
GO     ?= go

c ?=
r ?=
l ?=
o ?=

.PHONY: all build run cover clean

all: build

build:
	$(GO) build -o $(BINARY) $(MAIN)
run: build
	./$(BINARY) $(ARGS)

cover:
	@echo "Generating cover letter."
	$(GO) run $(MAIN) -c "$(c)" -r "$(r)" -l "$(l)" -o "$(o)"

clean:
	@clear
	@-rm -f $(BINARY)