FROM golang:1.27.5-alpine AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/relay ./cmd/server

FROM alpine:3.22

RUN apk add --no-cache ca-certificates wget
RUN adduser -D -H -u 10001 relay
WORKDIR /app
COPY --from=build /out/relay /app/relay
USER relay
EXPOSE 8080
ENTRYPOINT ["/app/relay"]
