.PHONY: up down logs test cov cov-services mock generate-api vet

up:
	docker compose up --build -d

down:
	docker compose down

logs:
	docker compose logs -f menu orders

test:
	go test ./...

cov:
	go test -cover ./...

cov-services:
	go test -cover ./internal/services/menuservice ./internal/services/orderservice

mock:
	mockery --config .mockery.yaml

generate-api:
	sh ./scripts/generate.sh

vet:
	go vet ./...
