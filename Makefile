BINARY := tk
PREFIX := $(HOME)/.local/bin

build:
	go build -o $(BINARY) .

install: build
	mkdir -p $(PREFIX)
	cp $(BINARY) $(PREFIX)/$(BINARY)
	@echo "installed $(BINARY) -> $(PREFIX)/$(BINARY)"

run: build
	./$(BINARY)

tidy:
	go mod tidy

test:
	go test ./...

.PHONY: build install run tidy test
