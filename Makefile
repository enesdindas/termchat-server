.PHONY: build run test clean docker-up docker-down

build:
	CGO_ENABLED=1 go build -o bin/termchat-server ./cmd/server

run:
	CGO_ENABLED=1 go run ./cmd/server

test:
	CGO_ENABLED=1 go test ./... -v

lint:
	go vet ./...

clean:
	rm -f bin/termchat-server termchat.db

docker-up:
	docker compose up --build -d

docker-down:
	docker compose down
