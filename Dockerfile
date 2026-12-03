FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY main.go .
RUN go mod init fly-edge-card && CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o server main.go

FROM scratch
COPY --from=builder /app/server /server
EXPOSE 8080
ENTRYPOINT ["/server"]
