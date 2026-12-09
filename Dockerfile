# syntax=docker/dockerfile:1
FROM golang:1.26.4-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ai-call-notes ./cmd/ai-call-notes \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/fakeai ./cmd/fakeai

FROM debian:bookworm-20251208-slim
# ffmpeg converts uploads, measures levels and mixes room recordings (see THIRD_PARTY_NOTICES).
RUN apt-get update \
 && apt-get install -y --no-install-recommends ffmpeg ca-certificates \
 && rm -rf /var/lib/apt/lists/* \
 && useradd --system --uid 10001 --home-dir /data app \
 && mkdir -p /data && chown app /data
COPY --from=build /out/ /usr/local/bin/
USER app
ENV DATA_DIR=/data LISTEN_ADDR=:8080
VOLUME /data
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s CMD ["/usr/local/bin/ai-call-notes", "-healthcheck"]
ENTRYPOINT ["/usr/local/bin/ai-call-notes"]
