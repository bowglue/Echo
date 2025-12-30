# Paths
DB_FILE=./database/media_manager.sqlite
MIGRATIONS=./internal/sql/migrations

start:
	go run ./cmd/api/main.go

sqlc:
	sqlc generate

migrate-up:
	migrate -path $(MIGRATIONS) -database "sqlite3://$(DB_FILE)" up

migrate-down:
	migrate -path $(MIGRATIONS) -database "sqlite3://$(DB_FILE)" down 1

graphql:
	go run github.com/99designs/gqlgen generate