.PHONY: build run test clean

build:
	go build -o bin/api-server ./cmd/api-server
	go build -o bin/market-ingester ./cmd/market-ingester

run: build
	./bin/api-server

test:
	go test -race ./...

clean:
	rm -rf bin/
