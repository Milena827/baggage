.PHONY: run build test gen

run:
	go run cmd/app/main.go

build:
	go build -o bin/baggage-service cmd/app/main.go

test:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

gen:
	../scripts/generate.sh
