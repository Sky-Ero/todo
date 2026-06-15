FROM golang:1.26-alpine AS dev
WORKDIR /app

RUN go install github.com/air-verse/air@latest

COPY go.mod go.sum ./
RUN go mod download

COPY . .

CMD ["air", "-c", ".air.toml"]

FROM golang:1.26-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/todo-app ./cmd/app/main.go


FROM alpine:3.19 AS prod
WORKDIR /

COPY --from=builder /app/todo-app /todo-app
EXPOSE 8080
ENTRYPOINT ["/todo-app"]

FROM golang:1.26-alpine AS migrate-builder

WORKDIR /migrator

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /migrator/migrate ./cmd/migrate/main.go

FROM golang:1.26-alpine AS migrate

WORKDIR /migrator

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ENTRYPOINT ["go", "run", "./cmd/migrate/main.go"]
