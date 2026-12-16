FROM golang:1.27.5

WORKDIR /app

COPY go.mod ./
COPY main.go ./

RUN go mod tidy && GOMAXPROCS=1 go build -p 1 -o main .

EXPOSE 8090

CMD ["./main"]