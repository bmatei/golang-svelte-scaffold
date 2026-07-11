FROM golang:1.24-alpine AS backend-builder
WORKDIR /app
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o server ./cmd/server

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /app/

COPY --from=backend-builder /app/server .
COPY --from=backend-builder /app/db ./db

EXPOSE 8080

CMD ["./server"]
