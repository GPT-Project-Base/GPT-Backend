.PHONY: setup docs build test run

setup:
	go mod tidy
docs:
	go run github.com/swaggo/swag/cmd/swag@v1.16.6 init --generalInfo main.go --output docs
build:
	go build -o gpt-backend main.go
test:
	go test -v
run:
	go run main.go
