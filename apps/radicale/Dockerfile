# syntax=docker/dockerfile:1

FROM docker.io/library/python:3.15.3-alpine@sha256:b46dfd4fb463bacd6f036b9d3aa7022cd407eefcee67e238ae25d8ce5817b4e3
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
