FROM golang:1.26.10-alpine AS base

WORKDIR /app

RUN apk add --no-cache ca-certificates git

ENV GOWORK=/app/go.work

# Workspace
COPY go.work ./

# All module metadata required by go.work
COPY common/go.mod common/
COPY protos/go.mod protos/
COPY gateway/go.mod gateway/
COPY task-service/go.mod task-service/
COPY user-service/go.mod user-service/
COPY email-service/go.mod email-service/

# Download dependencies
RUN cd email-service && go mod download -x

# Actual dependencies
COPY common/ common/
COPY protos/ protos/

# Current service
COPY email-service/ email-service/

FROM base AS dev

RUN go install github.com/air-verse/air@latest

WORKDIR /app/email-service

EXPOSE 5050

CMD ["air", "-c", "./docker/app/.air.toml"]

FROM base AS builder

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /bin/email-service ./email-service/cmd/email-service

FROM alpine:3.22 AS prod

WORKDIR /app/email-service

RUN apk add --no-cache ca-certificates

COPY --from=builder /bin/email-service ./bin/email-service

EXPOSE 5050

CMD ["./bin/email-service"]