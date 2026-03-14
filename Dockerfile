FROM golang:1.26.1-bookworm AS builder

WORKDIR /src

COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/shortlink ./cmd/server

FROM debian:bookworm-slim

WORKDIR /app

RUN useradd --create-home --uid 10001 appuser \
    && mkdir -p /data \
    && chown -R appuser:appuser /app /data

COPY --from=builder /out/shortlink /app/shortlink

ENV SHORTLINK_ADDR=:8080
ENV SHORTLINK_BASE_URL=http://localhost:8080
ENV SHORTLINK_DB_PATH=/data/shortlink.db

EXPOSE 8080

USER appuser

ENTRYPOINT ["/app/shortlink"]
