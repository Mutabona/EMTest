generate-docs:
	swag init -g cmd/app/main.go

build-run:
	docker compose up --build -d

run:
	docker compose up -d