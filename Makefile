.PHONY: run test seed

run:
	go run ./cmd/server

test:
	go test ./...

seed:
	go run ./cmd/server -seed-only
