FROM golang:1.22-alpine
RUN apk add --no-cache wget sqlite
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN go mod tidy && go build -o server ./cmd/server
EXPOSE 8080
CMD ["./server"]