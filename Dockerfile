FROM golang:1.25-alpine AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o /out/replicamonitor .

FROM alpine:3.22

LABEL maintainer="ArkhamKnight25"

RUN adduser -D -H replicamonitor
COPY --from=build /out/replicamonitor /bin/replicamonitor

EXPOSE 9104
USER replicamonitor
ENTRYPOINT ["/bin/replicamonitor"]
