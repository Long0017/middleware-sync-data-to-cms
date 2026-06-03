# Use the official Golang 1.22.3 image as the base image
FROM golang:1.22.3-alpine AS builder

# Set the working directory inside the container
WORKDIR /app

# Install git (required for some Go modules)
RUN apk add --no-cache git

# Copy go mod files first for better caching
COPY go.mod go.sum ./
RUN go mod download

# Copy the Go application source code
COPY . .

# Build the Go application inside the container
RUN CGO_ENABLED=0 GOOS=linux go build -o cms-ufx-middleware main.go

# Use a minimal base image for production
FROM alpine:3.18

# Set the working directory inside the container
WORKDIR /app

# Install essential packages only
RUN apk --no-cache add ca-certificates tzdata wget

# Set timezone
ENV TZ=Asia/Bangkok

# Copy the binary from builder stage
COPY --from=builder /app/cms-ufx-middleware .

# Create directory for .env file config (will be mounted from volume)
RUN mkdir -p /app/config

# Create a default .env file (will be overridden by volume mount)
RUN echo "# Default config - will be overridden by volume mount" > /app/config/.env

# Make sure the binary is executable
RUN chmod +x /app/cms-ufx-middleware

# Expose the port
EXPOSE 8885

# ✅ Add health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:8885/health || exit 1

# Command to run the executable when the container starts
CMD ["./cms-ufx-middleware"]

# ------ build docker ------
# docker build --platform=linux/amd64 -t cms-ufx-middleware-uat:v1.4 .  ##UAT
# docker build --platform=linux/amd64 -t cms-ufx-middleware-pro:v1.1 .  ## PRODUCTION
# docker build --platform=linux/amd64 -t cms-ufx-middleware-pro:v1.2 .  ## PRO - Updated customer info and short name

## --- TAG ----
# docker tag cms-ufx-middleware-uat:v1.4 jdb-card-docker-registry-01.jdb.local:5000/card-uat/cms-ufx-middleware-uat:v1.4  ##UAT
# docker tag cms-ufx-middleware-pro:v1.2 jdb-card-docker-registry-01.jdb.local:5000/card-pro/cms-ufx-middleware-pro:v1.2  ##PROD

# ----- push --------
# docker push jdb-card-docker-registry-01.jdb.local:5000/card-uat/cms-ufx-middleware-uat:v1.4  ##UAT
# docker push jdb-card-docker-registry-01.jdb.local:5000/card-pro/cms-ufx-middleware-pro:v1.2  ##PROD

# ------ Volume Mount Instructions ------
# In Portainer, create a volume or bind mount for config:
# Volume/Bind Mount: /path/to/your/config:/app/config
# 
# Example docker run with volume:
# docker run -d -p 8885:8885 -v /your/config/path:/app/config cms-ufx-middleware-uat:v1.4