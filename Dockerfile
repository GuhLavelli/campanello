FROM golang:1.22-alpine AS builder

RUN apk add --no-cache build-base

WORKDIR /src

COPY go.mod go.sum* ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=1 GOOS=linux go build -o /out/server     ./cmd/server
RUN CGO_ENABLED=1 GOOS=linux go build -o /out/createuser ./cmd/createuser


FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata sqlite-libs \
    && adduser -D -u 1000 app

WORKDIR /app

COPY --from=builder /out/server     /app/server
COPY --from=builder /out/createuser /app/createuser

RUN mkdir -p /app/data && chown -R app:app /app

USER app

EXPOSE 3000

CMD ["/app/server"]
