FROM golang:1.23-alpine AS build
WORKDIR /app
COPY go.mod ./
COPY . .
RUN go build -o /proxy ./cmd/proxy

FROM alpine:3.21
COPY --from=build /proxy /proxy
EXPOSE 8090
ENTRYPOINT ["/proxy"]
