# build stage
FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /movies-app

# final stage
FROM alpine:3.18
RUN apk add --no-cache ca-certificates
COPY --from=builder /movies-app /movies-app
EXPOSE 8080
ENTRYPOINT ["/movies-app"]
