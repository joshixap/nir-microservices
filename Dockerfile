FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod .
COPY internal ./internal
COPY cmd/lab ./cmd/lab
RUN CGO_ENABLED=0 go build -o /lab ./cmd/lab
FROM scratch
COPY --from=build /lab /lab
USER 65532
ENTRYPOINT ["/lab","-addr=:8080"]
