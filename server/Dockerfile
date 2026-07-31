FROM golang:1.25-alpine AS builder

RUN apk add --no-cache gcc musl-dev

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 GOOS=linux go build -o /chat-server .

FROM alpine:latest

RUN apk add --no-cache ca-certificates

WORKDIR /app
COPY --from=builder /chat-server .

ENV GIN_MODE=release
ENV DB_PATH=/app/data/chat.db
VOLUME /app/data
EXPOSE 8080

CMD ["./chat-server"]
