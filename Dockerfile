FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY go.mod go.sum main.go ./
RUN CGO_ENABLED=0 go build -o hellogo .

FROM alpine:3.20
RUN adduser -D -H app
USER app
WORKDIR /home/app
COPY --from=builder /app/hellogo .
EXPOSE 8080
CMD ["./hellogo"]