# Gunakan golang image untuk build
FROM golang:1.25-alpine AS builder

# Set workdir
WORKDIR /app

# Copy go mod dan download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy semua source code
COPY . .

# Build binary
RUN go build -o main .

# Stage kedua: lebih kecil
FROM alpine:latest

WORKDIR /root/

# Copy hasil build dari stage builder
COPY --from=builder /app/main .

# Expose port (sesuaikan dengan Fiber)
EXPOSE 3000

# Jalankan binary
CMD ["./main"]
