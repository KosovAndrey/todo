# Этап 1: Сборка
FROM golang:1.24.3-alpine AS builder

RUN apk add --no-cache git musl-locales postgresql-client

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Компиляция
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o /out/todo-app ./cmd/main.go


# Этап 2: Запуск
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata postgresql-client

WORKDIR /app

COPY --from=builder /out/todo-app /app/todo-app

COPY entrypoint.sh /app/entrypoint.sh
RUN chmod +x /app/entrypoint.sh

COPY config /app/config

ENTRYPOINT ["/app/entrypoint.sh"]
CMD ["./todo-app"]