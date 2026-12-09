# Third-party notices / サードパーティーのライセンス

ai-call-notes is licensed under Apache-2.0 (see LICENSE and NOTICE). It uses the
third-party software listed below; each is distributed under its own license, whose
full text ships with the respective package (Go module cache, Debian package
documentation in the image, or the upstream repository).

ai-call-notes 本体は Apache-2.0 です。以下のサードパーティー製ソフトウェアを利用しており、
それぞれのライセンスに従います。

## GPL / LGPL components — reported separately / GPL 系コンポーネント（別記）

These are **not linked into the ai-call-notes binary**. They are separate programs
installed in the Docker image and invoked as external processes.

| Component | Where | License |
|---|---|---|
| FFmpeg (Debian bookworm package `ffmpeg` and its libraries) | Docker runtime image only, called as an external command | LGPL-2.1-or-later; the Debian build enables GPL components, so the binaries as shipped are GPL-2.0-or-later. Source: https://packages.debian.org/source/bookworm/ffmpeg |

If you redistribute the Docker image, you must comply with the GPL for FFmpeg and the
other Debian packages in it (for example by pointing to the Debian source packages).
To avoid shipping FFmpeg, build your own image with an FFmpeg build of your choice, or
run the binary outside Docker with `FFMPEG_PATH`.

No AGPL components are used.

## Container images / コンテナイメージ

| Image | Use | License |
|---|---|---|
| `golang:1.26.4-bookworm` | build stage only (not shipped) | Go: BSD-3-Clause; Debian packages: various |
| `debian:bookworm-20251208-slim` | runtime base image | Debian packages: various (mostly GPL / LGPL / BSD / MIT) |
| `livekit/livekit-server:v1.13.7` | optional, `compose.livekit.yaml` | Apache-2.0 |

## Browser library / ブラウザ用ライブラリ

| Library | Use | License |
|---|---|---|
| livekit-client 2.22.4 (loaded from cdn.jsdelivr.net only when a call room is used) | call rooms in the demo page | Apache-2.0 |

## Go modules compiled into the binary / バイナリに含まれる Go モジュール

Generated with `go list -deps ./cmd/...`.

| Module | Version | License |
|---|---|---|
| buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go | v1.36.11-20260415201107-50325440f8f2.1 | Apache-2.0 |
| buf.build/go/protovalidate | v1.2.0 | Apache-2.0 |
| buf.build/go/protoyaml | v0.7.0 | Apache-2.0 |
| cel.dev/expr | v0.25.2 | Apache-2.0 |
| github.com/antlr4-go/antlr/v4 | v4.13.1 | BSD-3-Clause |
| github.com/benbjohnson/clock | v1.3.5 | MIT |
| github.com/beorn7/perks | v1.0.1 | MIT |
| github.com/bep/debounce | v1.2.1 | MIT |
| github.com/cespare/xxhash/v2 | v2.3.0 | MIT |
| github.com/dennwc/iters | v1.2.2 | MIT |
| github.com/frostbyte73/core | v0.1.1 | MIT |
| github.com/fsnotify/fsnotify | v1.10.1 | BSD-3-Clause |
| github.com/gammazero/deque | v1.2.1 | MIT |
| github.com/go-logr/logr | v1.4.3 | Apache-2.0 |
| github.com/go-logr/stdr | v1.2.2 | Apache-2.0 |
| github.com/golang-jwt/jwt/v5 | v5.3.1 | MIT |
| github.com/google/cel-go | v0.28.1 | Apache-2.0 |
| github.com/google/uuid | v1.6.0 | BSD-3-Clause |
| github.com/gorilla/websocket | v1.5.4-0.20250319132907-e064f32e3674 | BSD-2-Clause |
| github.com/jxskiss/base62 | v1.1.0 | MIT |
| github.com/klauspost/compress | v1.18.6 | Apache-2.0 |
| github.com/lithammer/shortuuid/v4 | v4.2.0 | MIT |
| github.com/livekit/mediatransportutil | v0.0.0-20260605212259-862d4a7bcb1e | Apache-2.0 |
| github.com/livekit/protocol | v1.49.0 | Apache-2.0 |
| github.com/livekit/psrpc | v0.7.2 | Apache-2.0 |
| github.com/livekit/server-sdk-go/v2 | v2.18.1 | Apache-2.0 |
| github.com/munnerz/goautoneg | v0.0.0-20191010083416-a7dc8b61c822 | BSD-3-Clause |
| github.com/nats-io/nats.go | v1.52.0 | Apache-2.0 |
| github.com/nats-io/nkeys | v0.4.16 | Apache-2.0 |
| github.com/nats-io/nuid | v1.0.1 | Apache-2.0 |
| github.com/pion/datachannel | v1.6.0 | MIT |
| github.com/pion/dtls/v3 | v3.1.4 | MIT |
| github.com/pion/ice/v4 | v4.2.7 | MIT |
| github.com/pion/interceptor | v0.1.45 | MIT |
| github.com/pion/logging | v0.2.4 | MIT |
| github.com/pion/mdns/v2 | v2.1.0 | MIT |
| github.com/pion/randutil | v0.1.0 | MIT |
| github.com/pion/rtcp | v1.2.16 | MIT |
| github.com/pion/rtp | v1.10.2 | MIT |
| github.com/pion/sctp | v1.10.0 | MIT |
| github.com/pion/sdp/v3 | v3.0.19 | MIT |
| github.com/pion/srtp/v3 | v3.0.11 | MIT |
| github.com/pion/stun/v3 | v3.1.5 | MIT |
| github.com/pion/transport/v4 | v4.0.2 | MIT |
| github.com/pion/turn/v5 | v5.0.9 | MIT |
| github.com/pion/webrtc/v4 | v4.2.15 | MIT |
| github.com/prometheus/client_golang | v1.23.2 | Apache-2.0 |
| github.com/prometheus/client_model | v0.6.2 | Apache-2.0 |
| github.com/prometheus/common | v0.68.1 | Apache-2.0 |
| github.com/puzpuzpuz/xsync/v4 | v4.5.0 | Apache-2.0 |
| github.com/redis/go-redis/v9 | v9.20.0 | BSD-2-Clause |
| github.com/twitchtv/twirp | v8.1.3+incompatible | Apache-2.0 |
| github.com/wlynxg/anet | v0.0.5 | BSD-3-Clause |
| github.com/zeebo/xxh3 | v1.1.0 | BSD-2-Clause |
| go.opentelemetry.io/otel | v1.44.0 | Apache-2.0 |
| go.uber.org/atomic | v1.11.0 | MIT |
| go.uber.org/multierr | v1.11.0 | MIT |
| go.uber.org/zap | v1.28.0 | MIT |
| go.uber.org/zap/exp | v0.3.0 | MIT |
| go.yaml.in/yaml/v3 | v3.0.4 | Apache-2.0 |
| golang.org/x/crypto | v0.52.0 | BSD-3-Clause |
| golang.org/x/exp | v0.0.0-20260603202125-055de637280b | BSD-3-Clause |
| golang.org/x/net | v0.55.0 | BSD-3-Clause |
| golang.org/x/sync | v0.20.0 | BSD-3-Clause |
| golang.org/x/sys | v0.45.0 | BSD-3-Clause |
| golang.org/x/text | v0.37.0 | BSD-3-Clause |
| golang.org/x/time | v0.15.0 | BSD-3-Clause |
| google.golang.org/genproto/googleapis/api | v0.0.0-20260526163538-3dc84a4a5aaa | Apache-2.0 |
| google.golang.org/genproto/googleapis/rpc | v0.0.0-20260526163538-3dc84a4a5aaa | Apache-2.0 |
| google.golang.org/grpc | v1.81.1 | Apache-2.0 |
| google.golang.org/protobuf | v1.36.11 | BSD-3-Clause |
| gopkg.in/yaml.v3 | v3.0.1 | Apache-2.0 |

The Go standard library and toolchain are BSD-3-Clause (https://go.dev/LICENSE).
