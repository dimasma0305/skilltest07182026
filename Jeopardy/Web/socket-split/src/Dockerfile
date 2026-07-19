FROM golang:1.24.4-bookworm AS build
WORKDIR /src
COPY challenge/go.mod challenge/go.sum ./
COPY challenge/main.go .
RUN go mod download
RUN CGO_ENABLED=0 go build -trimpath -o /socket-split .
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /socket-split /socket-split
EXPOSE 1337
ENTRYPOINT ["/socket-split"]
