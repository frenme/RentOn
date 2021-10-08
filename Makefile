.PHONY: up down logs test smoke fmt

up:
	docker compose up -d --build --wait

down:
	docker compose down

logs:
	docker compose logs -f --tail=100

test:
	docker compose --profile test run --rm --build test

smoke:
	sh docker/smoke.sh

fmt:
	docker run --rm -v "$$PWD":/src -w /src golang:1.17.1-alpine3.14 gofmt -l -w .
