# STAGE 1: The Builder
# Use a heavy image with all the Go tools to compile our code
FROM golang:1.25 as builder

WORKDIR /app

# Cache dependencies (so we don't download them every time)
COPY go.mod go.sum ./
RUN go mod download

# Copy source code and build
COPY . .
# Build a static binary named 'server'
RUN CGO_ENABLED=0 GOOS=linux go build -o server main.go

# STAGE 2: The Runner
# Switch to a tiny, empty image ("Distroless") for security
FROM gcr.io/distroless/static-debian12

WORKDIR /root/

# Copy only the compiled binary from the previous stage
COPY --from=builder /app/server .

# >>> ADD THIS LINE BELOW <<<
COPY index.html .

# Expose port 8080
EXPOSE 8080

# Run the server
CMD ["./server"]
