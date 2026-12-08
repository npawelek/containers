# syntax=docker/dockerfile:1

FROM docker.io/library/python:3.15.2-alpine@sha256:0f9552bb28711333da16915ec146f5e6bb44a7fdac9ced15dc17c2e0206346dd
ARG VERSION

RUN apk add --no-cache \
    catatonit \
    tzdata

RUN pip install --no-cache-dir --root-user-action=ignore "radicale[bcrypt,cheroot]==${VERSION}"

COPY config /etc/radicale/config
COPY entrypoint.py /entrypoint.py

RUN mkdir /data && chown nobody:nogroup /data

ENV \
  PYTHONDONTWRITEBYTECODE=1 \
  PYTHONUNBUFFERED=1

USER nobody:nogroup
WORKDIR /data
EXPOSE 5232

ENTRYPOINT ["/usr/bin/catatonit", "--", "python3", "/entrypoint.py"]
