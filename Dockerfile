FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 go build -o /out/house-price-bot ./cmd/server

FROM alpine:3.20
WORKDIR /app
RUN apk add --no-cache ca-certificates
COPY --from=build /out/house-price-bot /app/house-price-bot
COPY web /app/web
ENV HOST=0.0.0.0 PORT=8000
EXPOSE 8000
CMD ["/app/house-price-bot"]
