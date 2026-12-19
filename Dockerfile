FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/soul-api ./cmd/api

FROM alpine:3.21
RUN addgroup -S soul && adduser -S soul -G soul
WORKDIR /app
COPY --from=build /out/soul-api ./soul-api
USER soul
EXPOSE 8080
ENTRYPOINT ["./soul-api"]
