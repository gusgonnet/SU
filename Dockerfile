FROM golang:1.25.4 AS build
WORKDIR /go/src
COPY fleetapi ./fleetapi
COPY main.go .
COPY go.sum .
COPY go.mod .

ENV CGO_ENABLED=0

RUN go build -o fleetapi .


FROM scratch AS runtime
ENV GIN_MODE=release
COPY --from=build /go/src/fleetapi ./
COPY devices.csv .
EXPOSE 6733/tcp
ENTRYPOINT ["./fleetapi"]
