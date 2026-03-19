FROM golang:latest AS builder
WORKDIR /usr/src/app
COPY . .
WORKDIR /usr/src/app/payment
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o payment ./cmd/main.go

FROM scratch
COPY --from=builder /usr/src/app/payment/payment ./payment
CMD ["./payment"]
