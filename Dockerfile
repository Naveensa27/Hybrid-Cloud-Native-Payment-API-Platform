# Stage 1: Build Image
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o payment-api .

# Stage 2: Production distroless (Ultra-secure)
FROM gcr.io/distroless/static-debian12
WORKDIR /
COPY --from=builder /app/payment-api /payment-api
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/payment-api"]