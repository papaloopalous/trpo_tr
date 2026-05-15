FROM golang:1.25-alpine AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server ./cmd/server

FROM alpine:3.21

WORKDIR /app
COPY --from=build /app/server /app/server
COPY migrations /app/migrations
COPY docs /app/docs
COPY web /app/web
RUN mkdir -p /app/logs
EXPOSE 8080
CMD ["/app/server"]
