# syntax=docker/dockerfile:1.7
# Dockerfile — a-check (Muster: d-check/u-boot, gleiche Build-Familie).
# Jede Gate ist eine Stage (`docker build --target …`); Bases sind
# digest-gepinnt (AC-QA-03 Reproduzierbarkeit). Das Laufzeit-Image ist
# statisch gelinkt auf distroless/static (AC-QA-02, AC-FA-DIST-001).

# ---- deps ------------------------------------------------------------------
# Läuft auf der Plattform des Bau-Rechners ($BUILDPLATFORM), auch wenn das Ziel
# eine andere ist: die build-Stufe kompiliert per GOOS/GOARCH für die
# Ziel-Plattform, darum braucht der Mehr-Plattform-Bau keinen Emulator
# (ADR-0043). Bei einem Bau für die eigene Plattform ist beides dieselbe.
# Tag und Digest stehen woertlich in der FROM-Zeile: Dependabot liest nur eine
# woertliche Version (ADR-0044), und die Zeile ist der einzige Ort der Zahl.
FROM --platform=$BUILDPLATFORM golang:1.27.5@sha256:3e9fdd830830e9c6005d172aefd8a14aa1fd193c9975c6cb244b7810173f6d1a AS deps
WORKDIR /src
ENV GOFLAGS="-mod=readonly -buildvcs=false" \
    GOMODCACHE=/go/pkg/mod \
    GOCACHE=/root/.cache/go-build
COPY go.mod ./
COPY go.su[m] ./
RUN mkdir -p "$GOMODCACHE" && go mod download

# ---- compile ---------------------------------------------------------------
FROM deps AS compile
COPY . .
RUN CGO_ENABLED=0 go build -o /tmp/a-check ./cmd/a-check

# ---- lint ------------------------------------------------------------------
FROM golangci/golangci-lint:v2.16.0@sha256:8e228091f8898f4c47250baee41ec2a45efe3a4e8d34872a3d041b05ce86ff93 AS lint
# GOTOOLCHAIN=local: ein Image, dessen Go aelter ist als die go-Direktive in
# go.mod, bricht hier ab, statt eine Toolchain aus dem Netz zu laden (AC-QA-03).
WORKDIR /src
ENV GOFLAGS="-buildvcs=false" \
    GOTOOLCHAIN=local
COPY --from=deps /go/pkg/mod /go/pkg/mod
COPY . .
RUN golangci-lint run ./...

# ---- test ------------------------------------------------------------------
FROM deps AS test
COPY . .
RUN CGO_ENABLED=0 go test ./...

# ---- coverage --------------------------------------------------------------
# Kalibrierungs-Bindung (harness/README.md §Sensors): Schwelle via
# COVERAGE_THRESHOLD; Verfehlung ⇒ Carveout-Pflicht (AGENTS.md §3.6).
# `-coverpkg` misst über die Paketgrenzen von ./internal/... — sonst
# zählt nur paket-lokale Abdeckung (Integrationstests bekommen keine
# Cross-Package-Gutschrift). `pipefail` via SHELL, damit `go test … | tee`
# den Exit-Code nicht maskiert.
FROM deps AS coverage
SHELL ["/bin/bash", "-eo", "pipefail", "-c"]
ARG COVERAGE_THRESHOLD=90
ENV COVERAGE_THRESHOLD=${COVERAGE_THRESHOLD}
COPY . .
RUN mkdir -p /out && \
    COVERPKG=$(go list ./internal/... | tr '\n' ',' | sed 's/,$//') && \
    CGO_ENABLED=0 go test \
        -coverpkg="$COVERPKG" \
        -coverprofile=/out/coverage.out \
        -covermode=atomic \
        ./... && \
    go tool cover -func=/out/coverage.out | tee /out/coverage-func.txt && \
    bash tools/coverage-gate.sh /out/coverage-func.txt "$COVERAGE_THRESHOLD"

# ---- build -----------------------------------------------------------------
# TARGETOS/TARGETARCH setzt BuildKit je Ziel-Plattform; die runtime-Stufe
# darunter führt keinen Befehl aus und bleibt damit emulator-frei.
FROM deps AS build
ARG TARGETOS TARGETARCH
COPY . .
# VERSION ist die Ausgabe von `a-check --version`; die Stufe runtime schreibt
# denselben Wert ins Label. Beide Defaults haelt `make version-coherence` gleich,
# beide Werte prueft `make image-test`.
ARG VERSION=0.0.0-dev
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath \
    -ldflags="-s -w -X github.com/pt9912/a-check/internal/cli.version=$VERSION" -o /out/a-check ./cmd/a-check

# ---- runtime ---------------------------------------------------------------
FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab AS runtime
# VERSION fließt ins OCI-Label org.opencontainers.image.version; denselben Wert
# trägt das Binary aus der Stufe build. Die Release-Pipeline setzt ihn aus dem
# Git-Tag, `make image-test` prüft beide. Default für lokale Builds.
ARG VERSION=0.0.0-dev
LABEL org.opencontainers.image.source="https://github.com/pt9912/a-check" \
      org.opencontainers.image.description="a-check — sprach-agnostischer Hexagonal-Architektur-Checker (text-heuristisch, netzlos)." \
      org.opencontainers.image.title="a-check" \
      org.opencontainers.image.vendor="pt9912" \
      org.opencontainers.image.licenses="MIT" \
      org.opencontainers.image.version="${VERSION}"
COPY --from=build /out/a-check /a-check
ENTRYPOINT ["/a-check"]
