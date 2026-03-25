FROM golang:1.26.1 AS builder

WORKDIR /build

# build app
COPY . .
RUN go mod download

RUN CGO_ENABLED=0 go build -o /build/app ./main.go

FROM alpine:3.21.3

RUN adduser --disabled-password -u 1000 user
USER user

WORKDIR /app
COPY --chown=user:user --from=builder /build/app app

ENTRYPOINT [ "/app/app" ]