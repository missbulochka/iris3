run:
	go run cmd/app/main.go

up-env:
	docker compose up -d

down-env:
	docker compose down
