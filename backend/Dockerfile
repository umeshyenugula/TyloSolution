FROM golang:1.26-alpine AS builder
WORKDIR /app
RUN apk add --no-cache ca-certificates git
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /tylosolution-api ./cmd/api
RUN CGO_ENABLED=0 GOOS=linux go build -o /tylosolution ./cmd/admin

FROM alpine:3.21
WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata
COPY --from=builder /tylosolution-api /usr/local/bin/tylosolution-api
COPY --from=builder /tylosolution /usr/local/bin/tylosolution
RUN mkdir -p /app/storage_data
EXPOSE 8080
CMD ["tylosolution-api"]
