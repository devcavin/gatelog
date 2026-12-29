.PHONY: run test check

run:
	@test -f .env || { echo "Missing .env: run 'cp .env.sample .env' and fill in the values."; exit 1; }
	@set -a; . ./.env; set +a; go run ./cmd/gatelog

test:
	go test -race ./...

check:
	@test -z "$$(gofmt -l .)" || { echo "Not formatted with gofmt:"; gofmt -l .; exit 1; }
	go mod tidy -diff
	go vet ./...
	go test -race ./...
