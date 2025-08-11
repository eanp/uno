# ---------- Build stage ----------
FROM golang:1.22 AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ENV CGO_ENABLED=0
RUN go build -o /bin/uno ./cmd/server

# ---------- Runtime stage ----------
FROM debian:bookworm-slim
ARG DEBIAN_FRONTEND=noninteractive
# Official wkhtmltopdf .deb (0.12.6.1 r3)
ARG WKHTML_DEB_URL="https://github.com/wkhtmltopdf/packaging/releases/download/0.12.6.1-3/wkhtmltox_0.12.6.1-3.bookworm_amd64.deb"

RUN apt-get update && apt-get install -y --no-install-recommends \
      ca-certificates curl fontconfig libjpeg62-turbo libxrender1 \
      libx11-6 libxext6 libxft2 libfreetype6 libpng16-16 \
      xfonts-base xfonts-75dpi fonts-dejavu fonts-dejavu-core \
  && rm -rf /var/lib/apt/lists/*

RUN curl -fsSL -o /tmp/wk.deb "$WKHTML_DEB_URL" \
  && apt-get update && apt-get install -y /tmp/wk.deb \
  && rm -f /tmp/wk.deb \
  && wkhtmltopdf -V

WORKDIR /srv
RUN mkdir -p /srv/public/pdfs
COPY --from=builder /bin/uno /usr/local/bin/uno

EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8080/healthz || exit 1

CMD ["uno"]
