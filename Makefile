GO ?= go
VERSION ?= 2.0.1
LDFLAGS ?= -s -w -X 'main.version=$(VERSION)'

.PHONY: build test vet fmt release clean

build:
	$(GO) build -trimpath -ldflags "$(LDFLAGS)" -o github-stats .

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

fmt:
	gofmt -w .

release:
	./scripts/release.sh

clean:
	rm -rf github-stats dist
