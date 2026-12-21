FROM golang:1.27-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o mchub .

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/mchub .

ENTRYPOINT ["./mchub"]