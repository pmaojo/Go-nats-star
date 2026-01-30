FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o /bin/ingress ./cmd/ingress
RUN go build -o /bin/worker_inbound ./cmd/worker_inbound
RUN go build -o /bin/dispatcher ./cmd/dispatcher
RUN go build -o /bin/worker_recovery ./cmd/worker_recovery

FROM alpine:3.19

WORKDIR /app

COPY --from=builder /bin/ingress /app/ingress
COPY --from=builder /bin/worker_inbound /app/worker_inbound
COPY --from=builder /bin/dispatcher /app/dispatcher
COPY --from=builder /bin/worker_recovery /app/worker_recovery

# Default command (can be overridden)
CMD ["/app/ingress"]
