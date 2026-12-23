FROM golang:1.27 as build

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /payment-app ./cmd/api

FROM alpine:latest as run

COPY --from=build /payment-app /payment-app

EXPOSE 8081

ENTRYPOINT ["/payment-app"]
