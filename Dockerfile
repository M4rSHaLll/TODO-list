FROM golang:1.25-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/todo-app


FROM alpine:3.22

WORKDIR /app

RUN addgroup -S app && \
    adduser -S app -G app && \
    mkdir -p /data && \
    chown app:app /data

COPY --from=builder /out/todo-app ./todo-app
COPY --from=builder /src/web ./web

ENV TODO_HOST=0.0.0.0
ENV TODO_PORT=7540
ENV TODO_DBFILE=/data/scheduler.db

EXPOSE 7540
VOLUME ["/data"]

USER app

CMD ["./todo-app"]