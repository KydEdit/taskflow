.PHONY: dev backend frontend test build

dev:
	docker compose up --build

backend:
	go run ./cmd

frontend:
	cd frontend && npm run dev

test:
	go test ./cmd/... ./internal/...
	cd frontend && npm run build

build:
	docker build -t taskflow .
