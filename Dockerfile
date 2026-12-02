FROM golang:1.27.4-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/server .

FROM alpine:3.22
RUN apk --no-cache add ca-certificates && addgroup -S app && adduser -S -G app app
WORKDIR /app
COPY --from=builder /out/server /app/server
USER app
EXPOSE 8080 9090
ENTRYPOINT ["/app/server"]
CMD ["-http.addr=:8080", "-grpc.addr=:9090"]
