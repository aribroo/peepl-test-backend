FROM golang:1.21-alpine AS builder

RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o main .

FROM alpine:3.18

RUN apk --no-cache add ca-certificates tzdata wget

ENV TZ=Asia/Jakarta
WORKDIR /app

COPY --from=builder /app/main .

RUN adduser -D appuser
USER appuser

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:8080/api/v1/clients || exit 1

ENTRYPOINT ["./main"]
