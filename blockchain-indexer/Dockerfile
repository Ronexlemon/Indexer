# # Stage 1: Build
# FROM golang:1.22-alpine AS builder

# # Set the working directory inside the container
# WORKDIR /app

# # Copy go.mod and go.sum first (for caching dependencies)
# COPY go.mod go.sum ./

# # Download dependencies
# RUN go mod download

# # Copy the rest of the code
# COPY . .

# # Build the app from the cmd/app directory
# RUN go build -o main ./cmd/app

# # Stage 2: Run
# FROM alpine:3.20

# WORKDIR /app

# # Copy only the binary from the builder stage
# COPY --from=builder /app/main .



# # Run the binary
# CMD ["./main"]

# Stage 1: Build
FROM golang:1.24.3-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o main ./cmd/app

# Stage 2: Run
FROM alpine:3.20

WORKDIR /app
COPY --from=builder /app/main .

EXPOSE 8080
CMD ["./main"]
