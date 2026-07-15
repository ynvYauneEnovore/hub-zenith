FROM golang:1.25-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY *.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -o zenith-hub main.go

FROM alpine:latest
WORKDIR /root/
RUN apk --no-cache add ca-certificates

COPY --from=builder /app/zenith-hub .

EXPOSE 8081
CMD ["./zenith-hub"]