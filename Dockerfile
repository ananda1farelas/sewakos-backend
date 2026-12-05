# Build stage
FROM golang:1.27-alpine AS builder
WORKDIR /src
RUN apk add --no-cache ca-certificates git
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/sewakos .

# Runtime stage
FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata && addgroup -S app && adduser -S -G app app
WORKDIR /app
COPY --from=builder /out/sewakos /app/sewakos
USER app:app
EXPOSE 8080
ENTRYPOINT ["/app/sewakos"]
