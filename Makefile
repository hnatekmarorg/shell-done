.PHONY: build clean test version

# Default version if not set
VERSION ?= dev
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
DATE ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

# Build flags
LDFLAGS := -s -w
LDFLAGS += -X github.com/hnatekmarorg/shell-done/cmd.Version=$(VERSION)
LDFLAGS += -X github.com/hnatekmarorg/shell-done/cmd.Commit=$(COMMIT)
LDFLAGS += -X github.com/hnatekmarorg/shell-done/cmd.Date=$(DATE)

build:
	go build -ldflags "$(LDFLAGS)" -o shell-done .

clean:
	rm -f shell-done

test:
	go test ./...

version:
	@echo "Version: $(VERSION)"
	@echo "Commit: $(COMMIT)"
	@echo "Date: $(DATE)"

# Build for release (with tag from git)
release:
	VERSION=$$(git describe --tags --abbrev=0 2>/dev/null || echo "dev") \
	COMMIT=$$(git rev-parse --short HEAD) \
	DATE=$$(date -u +%Y-%m-%dT%H:%M:%SZ) \
	go build -ldflags "$(LDFLAGS)" -o shell-done .
