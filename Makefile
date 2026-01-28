BINARY_NAME=commit-speaker
PREFIX?=/usr/local
INSTALL_PATH=$(PREFIX)/bin

.PHONY: all build test clean install uninstall deps

all: build

deps:
	go mod tidy

build: deps
	go build -o $(BINARY_NAME) main.go

test:
	go test ./...

clean:
	rm -f $(BINARY_NAME)

install: build
	@echo "Installing $(BINARY_NAME) to $(INSTALL_PATH)..."
	mkdir -p $(INSTALL_PATH)
	cp $(BINARY_NAME) $(INSTALL_PATH)/$(BINARY_NAME)
	@echo "Successfully installed $(BINARY_NAME)!"

uninstall:
	@echo "Uninstalling $(BINARY_NAME) from $(INSTALL_PATH)..."
	rm -f $(INSTALL_PATH)/$(BINARY_NAME)
	@echo "Successfully uninstalled $(BINARY_NAME)!"
