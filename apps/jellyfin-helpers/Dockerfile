# syntax=docker/dockerfile:1

FROM docker.io/library/python:3.15.2-alpine@sha256:0f9552bb28711333da16915ec146f5e6bb44a7fdac9ced15dc17c2e0206346dd
ARG VERSION

RUN apk add --no-cache \
    deno \
    ffmpeg

RUN pip install --no-cache-dir --root-user-action=ignore "yt-dlp[default]==${VERSION}"

ENV \
  DENO_DIR=/tmp/deno \
  PYTHONDONTWRITEBYTECODE=1 \
  PYTHONUNBUFFERED=1 \
  XDG_CACHE_HOME=/tmp/cache

USER nobody:nogroup
WORKDIR /app

CMD ["python3", "/app/main.py", "serve"]
