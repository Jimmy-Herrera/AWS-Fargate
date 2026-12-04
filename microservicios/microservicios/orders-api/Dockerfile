FROM golang:1.26-alpine
WORKDIR /app
COPY go.mod .
COPY main.go .
RUN go mod tidy && go build -o orders-api .
EXPOSE 8002
CMD ["./orders-api"]