FROM golang:1.26-alpine AS build

RUN apk add --no-cache ca-certificates

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/schedule-service ./cmd/server

FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S app && adduser -S app -G app

COPY --from=build /app/schedule-service /usr/local/bin/schedule-service
COPY migrations/ /migrations/

USER app

EXPOSE 50055 8080

ENTRYPOINT ["schedule-service"]
