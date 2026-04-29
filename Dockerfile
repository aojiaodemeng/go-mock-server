FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod ./
COPY . ./

RUN go build -o go-mock-server .

FROM alpine:3.22

WORKDIR /app

COPY --from=builder /app/go-mock-server /app/go-mock-server

ENV PORT=8080
EXPOSE 8080

CMD ["/app/go-mock-server"]
