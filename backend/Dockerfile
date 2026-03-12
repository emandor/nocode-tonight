FROM golang:1.24-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/server ./cmd/server

FROM alpine:3.20

WORKDIR /app

RUN adduser -D -u 10001 app

COPY --from=build /out/server /app/server

RUN mkdir -p /app/data/uploads && chown -R app:app /app

USER app

ENV BACKEND_DB_PATH=/app/data/sam.db
ENV BACKEND_ADDR=:8080
ENV BACKEND_UPLOAD_DIR=/app/data/uploads

EXPOSE 8080

CMD ["/app/server"]
