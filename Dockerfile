# syntax=docker/dockerfile:1
FROM golang:1.26 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/tripweather ./cmd/tripweather \
 && mkdir /out/data

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=build /out/tripweather /app/tripweather
COPY --from=build --chown=65532:65532 /out/data /app/data
ENV DB_PATH=/app/data/trip-weather.db GOMEMLIMIT=200MiB
EXPOSE 8080
ENTRYPOINT ["/app/tripweather"]