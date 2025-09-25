FROM golang:1.24-alpine

RUN apk add --no-cache gcc musl-dev sqlite-dev git

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download
COPY . .

# Enable CGO and build the application with SQLite build tags for musl compatibility
ENV CGO_ENABLED=1
ENV CGO_CFLAGS="-D_LARGEFILE64_SOURCE"
RUN go build -tags "libsqlite3 sqlite_omit_load_extension" -o main ./cmd/main.go

EXPOSE 8080
CMD ["./main"]