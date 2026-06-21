BINARY := tk

# Install next to wherever your `tk` already lives (GOBIN) so the new binary
# actually replaces the one on PATH. Override with: make install PREFIX=~/.local/bin
GOBIN := $(shell go env GOBIN)
ifeq ($(strip $(GOBIN)),)
GOBIN := $(shell go env GOPATH)/bin
endif
PREFIX ?= $(GOBIN)

DEST   := $(PREFIX)/$(BINARY)
BACKUP := $(PREFIX)/$(BINARY).old

build:
	go build -o $(BINARY) .

# install preserves any existing binary (your old tk) as tk.old on first install,
# so `make uninstall` can put it back. Re-installs keep that original backup.
install: build
	@mkdir -p $(PREFIX)
	@if [ -e "$(DEST)" ] && [ ! -e "$(BACKUP)" ]; then \
		cp "$(DEST)" "$(BACKUP)"; \
		echo "backed up existing $(BINARY) -> $(BACKUP)"; \
	fi
	@cp $(BINARY) "$(DEST)"
	@echo "installed $(BINARY) -> $(DEST)"
	@resolved=$$(command -v $(BINARY) 2>/dev/null); \
	if [ -n "$$resolved" ] && [ "$$resolved" != "$(DEST)" ]; then \
		echo "NOTE: 'tk' on PATH still resolves to $$resolved"; \
		echo "      put $(PREFIX) earlier on PATH, or run $(DEST) directly"; \
	fi

# uninstall removes the new binary and restores the backed-up old one if present.
uninstall:
	@if [ -e "$(BACKUP)" ]; then \
		mv -f "$(BACKUP)" "$(DEST)"; \
		echo "restored previous $(BINARY) <- $(BACKUP)"; \
	elif [ -e "$(DEST)" ]; then \
		rm -f "$(DEST)"; \
		echo "removed $(DEST)"; \
	else \
		echo "nothing installed at $(DEST)"; \
	fi

# reinstall rebuilds and reinstalls while keeping the original backup intact.
reinstall:
	@$(MAKE) --no-print-directory uninstall
	@$(MAKE) --no-print-directory install

run: build
	./$(BINARY)

tidy:
	go mod tidy

test:
	go test ./...

clean:
	rm -f $(BINARY)

.PHONY: build install uninstall reinstall run tidy test clean
