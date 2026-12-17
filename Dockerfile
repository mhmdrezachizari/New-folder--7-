FROM golang:1.26.4 AS build
WORKDIR /src
COPY go.mod go.sum ./
COPY main.go ./
COPY database ./database
COPY products ./products
RUN CGO_ENABLED=0 go build -o /store .

FROM debian:bookworm-slim
WORKDIR /data
COPY --from=build /store /usr/local/bin/store
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/store"]
