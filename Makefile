.PHONY: run test unit coverage integration compose-up compose-down

run:
	go run ./cmd/server

test:
	go test ./...

unit:
	go test ./internal/domain/... ./internal/usecase/... ./internal/config ./pkg/logging ./pkg/metrics

coverage:
	go test -covermode=count -coverprofile=coverage.out ./internal/domain/... ./internal/usecase/... ./internal/config
	go tool cover -func=coverage.out
	go tool cover -html=coverage.out -o coverage.html
	@go tool cover -func=coverage.out | awk '/total:/ { if ($$3 != "100.0%") { print "unit coverage is " $$3; exit 1 } }'

integration:
	go test -tags=integration ./...

compose-up:
	docker compose up --build

compose-down:
	docker compose down -v
