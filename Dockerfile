FROM golang:1.25.0 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/server ./cmd/server

FROM debian:bookworm-slim

RUN groupadd -r appuser && useradd -r -g appuser -d /app appuser

WORKDIR /app

COPY --from=builder /out/server /app/server
COPY config-analysis.yaml /app/config-analysis.yaml
COPY sql/schema.sql /app/sql/schema.sql

RUN chown -R appuser:appuser /app

EXPOSE 9091

ENV CONFIG_PATH=/app/config-analysis.yaml

USER appuser

CMD ["/app/server"]
