FROM golang:1.27.1-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o landing-backend ./cmd/server

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/

COPY --from=builder /app/landing-backend .
COPY --from=builder /app/uploads ./uploads
COPY --from=builder /app/public ./public

EXPOSE 8080
CMD ["./landing-backend"]