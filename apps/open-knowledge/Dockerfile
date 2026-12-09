# syntax=docker/dockerfile:1

FROM docker.io/library/node:24-trixie-slim@sha256:dba4ec110a0d6a2f5c030319586a231e634325e344b80577e25f9cbf303aa6f7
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
