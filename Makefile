EXECUTABLE := tubetap
VERSION    ?= $(shell git describe --tags --always --long --dirty 2>/dev/null || echo dev)

HOSTOS   := $(shell go env GOHOSTOS)
HOSTARCH := $(shell go env GOHOSTARCH)

# Strip debug info (-s -w) + reproducible paths (-trimpath) for every build.
LDFLAGS  := -s -w -X main.version=$(VERSION)
GOBUILD  = CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)"

# Cross-compile matrix as <os>_<arch>; add new targets here only.
PLATFORMS := windows_amd64 linux_amd64 darwin_amd64

# Default build lands in bin/ for the host platform (.exe on Windows).
BIN := bin/$(EXECUTABLE)$(if $(filter windows,$(HOSTOS)),.exe,)

.PHONY: default build test clean help $(PLATFORMS)

default: ## Build for the host platform
	@mkdir -p $(dir $(BIN))
	$(GOBUILD) -o $(BIN) ./cmd/$(EXECUTABLE)

test: ## Run unit tests
	go test ./...

build: $(PLATFORMS) ## Cross-compile for all platforms
	@echo version: $(VERSION)

# Generate one phony alias + real output target per platform.
define PLATFORM_rule
build/$(EXECUTABLE)_$(1)_$(2)$(3):
	@mkdir -p build
	@echo building $$@ ...
	GOOS=$(1) GOARCH=$(2) $(GOBUILD) -o $$@ ./cmd/$(EXECUTABLE)
$(1)_$(2): build/$(EXECUTABLE)_$(1)_$(2)$(3)
endef

$(foreach p,$(PLATFORMS),$(eval $(call PLATFORM_rule,$(firstword $(subst _, ,$(p))),$(lastword $(subst _, ,$(p))),$(if $(filter windows_%,$(p)),.exe,))))

clean: ## Remove previous builds
	rm -f build/$(EXECUTABLE)_* $(BIN)

help: ## Display available commands
	@grep -hE '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'
