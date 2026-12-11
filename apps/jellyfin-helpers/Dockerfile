# syntax=docker/dockerfile:1

FROM docker.io/library/python:3.15.3-alpine@sha256:b46dfd4fb463bacd6f036b9d3aa7022cd407eefcee67e238ae25d8ce5817b4e3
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
