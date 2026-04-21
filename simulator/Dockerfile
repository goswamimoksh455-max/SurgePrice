# FILE: simulator/Dockerfile
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod ./
# BUG-03 fix: go.sum may not exist initially, copy only if present
COPY go.su[m] ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /simulator ./cmd/simulator/

FROM alpine:3.19
COPY --from=builder /simulator /simulator
ENTRYPOINT ["/simulator"]
