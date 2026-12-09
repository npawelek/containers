# syntax=docker/dockerfile:1

FROM docker.io/library/python:3.15.2-alpine@sha256:5958ff510401d845cd39ae2c4a56503425026b4a9b344d86df5454918adbee79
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
