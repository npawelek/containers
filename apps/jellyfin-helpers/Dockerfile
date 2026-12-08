# syntax=docker/dockerfile:1

FROM docker.io/library/python:3.15.2-alpine@sha256:5958ff510401d845cd39ae2c4a56503425026b4a9b344d86df5454918adbee79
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
