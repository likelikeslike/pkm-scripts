.PHONY: all build generator metadata images colorscripts database binary install uninstall

BUILD_DIR=build
PKM_BIN_PATH=$(BUILD_DIR)/pkm-scripts
GEN_BIN_PATH=$(BUILD_DIR)/generator
INSTALL_PATH=~/.local/bin
SPRITES_JSON=$(BUILD_DIR)/sprite.json
IMAGES_DIR=$(BUILD_DIR)/images
EMBEDDED_DATA_DIR=internal/pokemon/data
COLORSCRIPTS_DIR=${EMBEDDED_DATA_DIR}/colorscripts
GO_BUILD_FLAGS=-trimpath -ldflags="-s -w -buildid="

all: build

build: generator metadata images colorscripts data binary
	@echo "Build complete"

generator:
	@echo "Building generator..."
	@go build $(GO_BUILD_FLAGS) -o $(GEN_BIN_PATH) ./cmd/generator

metadata:
	@echo "Generating sprite metadata..."
	@./$(GEN_BIN_PATH) list -output $(SPRITES_JSON)

images:
	@echo "Downloading sprite images..."
	@./$(GEN_BIN_PATH) scrape -sprites $(SPRITES_JSON) -output $(IMAGES_DIR) -shiny=true -skip-existing=true

colorscripts:
	@echo "Removing existing colorscripts..."
	@rm -rf $(COLORSCRIPTS_DIR)
	@echo "Generating colorscripts..."
	@./$(GEN_BIN_PATH) generate -sprites $(SPRITES_JSON) -input $(IMAGES_DIR) -output $(COLORSCRIPTS_DIR) -shiny=true

database:
	@echo "Generating embedded database..."
	@./$(GEN_BIN_PATH) database -sprites $(SPRITES_JSON) -output $(EMBEDDED_DATA_DIR)/pokemon.db

binary:
	@echo "Building pkm-scripts..."
	@go build $(GO_BUILD_FLAGS) -o $(PKM_BIN_PATH) ./cmd/pkm-scripts

install: build
	@echo "Installing pkm-scripts to $(INSTALL_PATH)..."
	@cp $(PKM_BIN_PATH) $(INSTALL_PATH)/
	@chmod 755 $(INSTALL_PATH)/$(notdir $(PKM_BIN_PATH))
	@echo "Installation complete"
	@echo "Run 'pkm-scripts --help' to get started"

uninstall:
	@echo "Removing pkm-scripts from $(INSTALL_PATH)..."
	@rm -f $(INSTALL_PATH)/$(notdir $(PKM_BIN_PATH))
	@echo "Uninstalled"

.DEFAULT_GOAL := build
