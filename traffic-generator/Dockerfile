FROM golang:1.24-alpine AS builder
WORKDIR /app
# Copy modules and sum first for cached builds
COPY go.mod ./
RUN go mod download
COPY main.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -o qsp-generator main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/qsp-generator .
EXPOSE 8080
CMD ["./qsp-generator"]