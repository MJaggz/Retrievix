FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /out/retrievix ./cmd/retrievix
RUN mkdir -p /out/retrievix-data && touch /out/retrievix-data/.keep

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=build /out/retrievix /app/retrievix
COPY --chown=nonroot:nonroot --from=build /out/retrievix-data /var/lib/retrievix
EXPOSE 8080
USER nonroot:nonroot
HEALTHCHECK --interval=10s --timeout=3s --start-period=10s --retries=3 CMD ["/app/retrievix", "healthcheck"]
ENTRYPOINT ["/app/retrievix"]
