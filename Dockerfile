# FROM golang:1.21-alpine
FROM golang:1.25-alpine

# Install dependencies untuk go mod
RUN apk add --no-cache git ca-certificates

WORKDIR /app

# Copy modul dulu
COPY go.mod go.sum ./
RUN go mod download

# Copy seluruh project
COPY . .

# Build semua binaries
RUN go build -o rabbitmq-app ./rabbitmq/main.go
# RUN go build -o consume-rabbitmq ./consume-rabbitmq/main.go
RUN go build -o consume-rabbitmq-app ./consume-rabbitmq/main.go
RUN go build -o publisher-app ./publisher/main.go
RUN go build -o subscriber-app ./subscriber/main.go
RUN go build -o restapi-app ./restapi/main.go

# Default CMD (bisa override di docker-compose)
CMD ["./restapi"]