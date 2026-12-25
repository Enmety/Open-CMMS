.PHONY: build test run dist

build:
	CGO_ENABLED=0 go build -o dist/cmms ./cmd/cmms

test:
	go test ./...

run:
	CGO_ENABLED=0 go run ./cmd/cmms -addr :8080 -data ./data

dist:
	mkdir -p dist
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o dist/cmms-linux-amd64 ./cmd/cmms
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o dist/cmms-linux-arm64 ./cmd/cmms
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -o dist/cmms-darwin-amd64 ./cmd/cmms
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -o dist/cmms-darwin-arm64 ./cmd/cmms
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o dist/cmms-windows-amd64.exe ./cmd/cmms
