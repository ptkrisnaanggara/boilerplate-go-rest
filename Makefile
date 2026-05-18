build:
	go build -o main .

test:
	go test -race ./...

swag:
	swag init

run:
	air

fmt:
	go fmt ./...

tidy:
	go mod tidy

migrate:
	go run . migrate:all

seed:
	go run . db:seed

fresh:
	go run . migrate:fresh
