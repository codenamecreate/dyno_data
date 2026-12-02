# syntax=docker/dockerfile:1

FROM node:20-bookworm-slim AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json* ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.24-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/web/dist ./embed/dist
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/dyno_data ./cmd/dyno_data

FROM debian:bookworm-slim AS runtime
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates && rm -rf /var/lib/apt/lists/*
RUN useradd --create-home --uid 1000 dyno
COPY --from=build /out/dyno_data /usr/local/bin/dyno_data
USER dyno
WORKDIR /home/dyno
ENV DYNO_DATA_ADDR=0.0.0.0:8080
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/dyno_data", "serve"]