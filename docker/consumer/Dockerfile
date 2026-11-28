FROM golang:1.27.4-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /consumer ./cmd/consumer

FROM alpine:3.22
COPY --from=build /consumer /consumer
ENTRYPOINT ["/consumer"]
