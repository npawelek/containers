# syntax=docker/dockerfile:1

FROM docker.io/library/python:3.15.3-alpine@sha256:13776e2caf0d34b5e76aedb7cec8682d4912b694e2cfda15ec7391124c1d211b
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
