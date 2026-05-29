.PHONY: build run gen-proto test lint

build:
	go build ./...

run:
	go run ./main.go

gen-proto:
	bash scripts/gen-proto.sh

test:
	go test ./...

lint:
	go vet ./...
