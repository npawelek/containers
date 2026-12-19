# syntax=docker/dockerfile:1

FROM docker.io/library/node:24-trixie-slim@sha256:fc3d17e5f2086c620cceb5410af6a7b1e44e6e3079865fbd991101784c896fe6
ARG VERSION

RUN apt-get update \
  && apt-get install -y --no-install-recommends \
    ca-certificates \
    catatonit \
    git \
    tzdata \
  && rm -rf /var/lib/apt/lists/*

RUN npm install --global "@inkeep/open-knowledge@${VERSION}" \
  && npm cache clean --force

COPY --chmod=755 entrypoint.sh /entrypoint.sh

RUN mkdir /data && chown node:node /data

ENV \
  OK_BIND=0.0.0.0 \
  PORT=8080

USER node:node
WORKDIR /data

ENTRYPOINT ["/usr/bin/catatonit", "--", "/entrypoint.sh"]
