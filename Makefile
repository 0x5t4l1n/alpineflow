GO ?= go
OUT ?= assets/alpineflow.svg

.PHONY: all generate test fmt vet validate clean

all: fmt vet test generate validate

generate:
	$(GO) run . --width 1920 --height 1080 --seed 42 --output $(OUT)

fmt:
	$(GO) fmt ./...

vet:
	$(GO) vet ./...

test:
	$(GO) test ./...

validate:
	$(GO) run . --validate assets/alpineflow.svg
	$(GO) run . --validate assets/alpineflow-static.svg

clean:
	rm -f alpineflow
