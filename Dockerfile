FROM golang:1.27.5

WORKDIR /app

COPY go.mod ./
COPY main.go ./

RUN go mod tidy
RUN go build -o main .

EXPOSE 8080

CMD ["./main"]