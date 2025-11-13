build:
	docker-compose build todo

run:
	docker-compose up todo

test:
	go test -v ./...

migrate:
	migrate -path ./schema -database 'postgres://kosovandrey:andreykosov@localhost:/postgres?sslmode=disable' up

swag:
	swag init -g cmd/main.go

