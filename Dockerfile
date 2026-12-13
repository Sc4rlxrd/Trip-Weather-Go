# syntax=docker/dockerfile:1
FROM --platform=$BUILDPLATFORM golang:1.26 AS build
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN GOOS=$TARGETOS GOARCH=$TARGETARCH CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/gateway ./cmd/gateway \
 && GOOS=$TARGETOS GOARCH=$TARGETARCH CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/tripweather ./cmd/tripweather \
 && mkdir /out/data

FROM gcr.io/distroless/static-debian12:nonroot AS gateway
WORKDIR /app
COPY --from=build /out/gateway /app/gateway
ENV GOMEMLIMIT=100MiB
EXPOSE 8080
ENTRYPOINT ["/app/gateway"]

# Último estágio = alvo padrão de "docker build ."
FROM gcr.io/distroless/static-debian12:nonroot AS api
WORKDIR /app
COPY --from=build /out/tripweather /app/tripweather
COPY --from=build --chown=65532:65532 /out/data /app/data
ENV DB_PATH=/app/data/trip-weather.db GOMEMLIMIT=200MiB
EXPOSE 8080
ENTRYPOINT ["/app/tripweather"]