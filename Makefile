GOFILES := $(shell find . -name '*.go')
COVERFILE    := coverage.out
ADDLICENSE_VERSION ?= v1.2.0
GOLANGCI_LINT_VERSION ?= v2.15.0

.PHONY: all ci tidy fmt vet lint test cover license clean

all: tidy fmt vet lint test cover license

ci: tidy fmt vet lint test license

tidy:
	go mod tidy
	go mod verify

fmt:
	gofmt -s -w $(GOFILES)

vet:
	go vet ./...

lint:
	go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION) run --timeout=5m

test:
	go test -race -count=1 ./...

cover:
	go test -covermode=atomic -coverprofile=$(COVERFILE) ./...
	go tool cover -func=$(COVERFILE) | tail -n1

license:
	go run github.com/google/addlicense@$(ADDLICENSE_VERSION) -c "Abion AB" -l apache -s=only .

clean:
	rm -f $(COVERFILE)
