FROM golang:1.27.5

WORKDIR /app

COPY go.mod ./
COPY main.go ./

RUN go mod tidy && go build -o main .

EXPOSE 8090

CMD ["./main"]