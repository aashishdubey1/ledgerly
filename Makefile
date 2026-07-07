include .env 
export 

DB_URL=postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)


dev:
	go run cmd/api/main.go


migrate-create:
	migrate create -ext sql -dir migrations -seq $(name)

migrate-up: 
	migrate -path migrations -database "$(DB_URL)" up

migrate-down:
	migrate -path migrations -database "$(DB_URL)" down

