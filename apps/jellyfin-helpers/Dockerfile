# syntax=docker/dockerfile:1

FROM docker.io/library/python:3.15.3-alpine@sha256:48c53a5a356e3f955049f568808a1497e3d2fed2db1f792b6525218e3bf7d8c7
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
