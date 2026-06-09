.PHONY: run build tidy migrate-up migrate-down migrate-create docker-up docker-down

run:
	go run cmd/main.go

build:
	go build -o bin/rately cmd/main.go

tidy:
	go mod tidy

migrate-up:
	migrate -database "mysql://$(DB_USER):$(DB_PASSWORD)@tcp($(DB_HOST):$(DB_PORT))/$(DB_NAME)?charset=utf8mb4&parseTime=True&loc=Local" -path database/migrations up

migrate-down:
	migrate -database "mysql://$(DB_USER):$(DB_PASSWORD)@tcp($(DB_HOST):$(DB_PORT))/$(DB_NAME)?charset=utf8mb4&parseTime=True&loc=Local" -path database/migrations down

migrate-create:
	migrate create -ext sql -dir database/migrations -seq $(name)

docker-up:
	docker compose up -d

docker-down:
	docker compose down