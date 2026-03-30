BINARY  = kicklive
CMD     = ./cmd/kicklive
VERSION = $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS = -ldflags "-s -w -X main.version=$(VERSION)"

.PHONY: build run tidy clean release

build:
	go build $(LDFLAGS) -o $(BINARY) $(CMD)

run:
	go run $(CMD) -port 8080 -secret admin1234

tidy:
	go mod tidy

clean:
	rm -f $(BINARY)

release:
	GOOS=linux   GOARCH=amd64 go build $(LDFLAGS) -o dist/$(BINARY)-linux-amd64   $(CMD)
	GOOS=darwin  GOARCH=arm64 go build $(LDFLAGS) -o dist/$(BINARY)-darwin-arm64  $(CMD)
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o dist/$(BINARY)-windows-amd64.exe $(CMD)
