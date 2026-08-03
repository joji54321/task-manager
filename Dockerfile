FROM golang:1.26.2-alpine AS builder

WORKDIR /src

RUN apk add --no-cache ca-certificates git

COPY go.mod go.sum ./
RUN go mod download
RUN go install -tags 'mysql' github.com/golang-migrate/migrate/v4/cmd/migrate@v4.18.3

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build \
	-trimpath \
	-ldflags="-s -w" \
	-o /out/taskmanager-api \
	./cmd/api

FROM alpine:3.22 AS runtime

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata \
	&& addgroup -S app \
	&& adduser -S -G app app

COPY --from=builder /out/taskmanager-api /usr/local/bin/taskmanager-api
COPY --from=builder /go/bin/migrate /usr/local/bin/migrate
COPY config ./config
COPY migrations ./migrations

USER app

EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/taskmanager-api"]
CMD ["-c", "/app/config/local.yml"]
