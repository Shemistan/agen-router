# Builder stage
FROM golang:1.23.4-alpine AS builder

ARG GOPROXY=https://proxy.golang.org,direct
ENV GOPROXY=${GOPROXY}

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download || \
    (export GOPROXY=direct && go mod download) || \
    (export GOPRIVATE=* && export GOPROXY=direct && go mod download)

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o app ./cmd/app/main.go

# Runtime stage
FROM alpine:latest

WORKDIR /app

RUN apk --no-cache add postgresql-client

COPY --from=builder /app/app .

EXPOSE 8080

CMD ["./app"]
