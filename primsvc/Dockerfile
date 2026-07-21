FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o primsvc ./cmd/url-shortener/main.go

FROM alpine:3.24.1

WORKDIR /app

COPY --from=builder /app/primsvc .

CMD ["./primsvc"]
