
GOFILES := $(shell find . -name '*.go')
COVERFILE    := coverage.out

.PHONY: all ci tidy fmt vet lint test cover license clean tools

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
	golangci-lint run --timeout=5m

test:
	go test -race -count=1 ./...

cover:
	go test -covermode=atomic -coverprofile=$(COVERFILE) ./...
	go tool cover -func=$(COVERFILE) | tail -n1

license:
	addlicense -c "Abion AB" -l apache -s=only .

clean:
	rm -f $(COVERFILE)

tools:
	go install github.com/google/addlicense@latest
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.5.0