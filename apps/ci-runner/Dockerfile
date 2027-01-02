# syntax=docker/dockerfile:1

FROM ghcr.io/catthehacker/ubuntu:runner-26.04@sha256:0e4121b5dae5a4af1919be8ceacdaca0d03f71d337f877eee831c36c80c02d11
ARG VERSION
ARG TARGETARCH

# renovate: datasource=github-releases depName=fluxcd/flux-schema
ARG FLUX_SCHEMA_VERSION=v0.18.1
# renovate: datasource=github-releases depName=gitleaks/gitleaks
ARG GITLEAKS_VERSION=v8.30.1
# renovate: datasource=pypi depName=pre-commit versioning=pep440
ARG PRE_COMMIT_VERSION=4.7.0
# renovate: datasource=github-releases depName=koalaman/shellcheck
ARG SHELLCHECK_VERSION=v0.12.0
# renovate: datasource=github-releases depName=getsops/sops
ARG SOPS_VERSION=v3.13.3

SHELL ["/bin/bash", "-euo", "pipefail", "-c"]
USER root
WORKDIR /tmp/tools

RUN file="flate_${VERSION#v}_linux_${TARGETARCH}.tar.gz"; \
  url="https://github.com/home-operations/flate/releases/download/${VERSION}"; \
  curl -fsSLO "${url}/${file}"; \
  echo "$(curl -fsSL "${url}/${file}.sha256" | awk '{print $1}')  ${file}" | sha256sum -c -; \
  tar xzf "${file}" -C /usr/local/bin --no-same-owner flate; \
  rm -rf /tmp/tools/*

RUN file="flux-schema_${FLUX_SCHEMA_VERSION#v}_linux_${TARGETARCH}.tar.gz"; \
  url="https://github.com/fluxcd/flux-schema/releases/download/${FLUX_SCHEMA_VERSION}"; \
  curl -fsSLO "${url}/${file}"; \
  curl -fsSL "${url}/flux-schema_${FLUX_SCHEMA_VERSION#v}_checksums.txt" | grep " ${file}$" | sha256sum -c -; \
  tar xzf "${file}" -C /usr/local/bin --no-same-owner flux-schema; \
  rm -rf /tmp/tools/*

RUN file="gitleaks_${GITLEAKS_VERSION#v}_linux_${TARGETARCH/amd64/x64}.tar.gz"; \
  url="https://github.com/gitleaks/gitleaks/releases/download/${GITLEAKS_VERSION}"; \
  curl -fsSLO "${url}/${file}"; \
  curl -fsSL "${url}/gitleaks_${GITLEAKS_VERSION#v}_checksums.txt" | grep " ${file}$" | sha256sum -c -; \
  tar xzf "${file}" -C /usr/local/bin --no-same-owner gitleaks; \
  rm -rf /tmp/tools/*

RUN file="sops-${SOPS_VERSION}.linux.${TARGETARCH}"; \
  url="https://github.com/getsops/sops/releases/download/${SOPS_VERSION}"; \
  curl -fsSLO "${url}/${file}"; \
  curl -fsSL "${url}/sops-${SOPS_VERSION}.checksums.txt" | grep " ${file}$" | sha256sum -c -; \
  install -m 755 "${file}" /usr/local/bin/sops; \
  rm -rf /tmp/tools/*

# No checksum file is published
RUN url="https://github.com/koalaman/shellcheck/releases/download/${SHELLCHECK_VERSION}"; \
  curl -fsSL "${url}/shellcheck-${SHELLCHECK_VERSION}.linux.$(uname -m).tar.gz" \
    | tar xz -C /usr/local/bin --no-same-owner --strip-components=1 "shellcheck-${SHELLCHECK_VERSION}/shellcheck"

ENV PRE_COMMIT_HOME=/opt/pre-commit/cache

RUN python3 -m venv /opt/pre-commit/venv; \
  /opt/pre-commit/venv/bin/pip install --no-cache-dir "pre-commit==${PRE_COMMIT_VERSION}"; \
  ln -s /opt/pre-commit/venv/bin/pre-commit /usr/local/bin/pre-commit; \
  install -d -o runner -g runner "${PRE_COMMIT_HOME}"

COPY .pre-commit-config.yaml /opt/pre-commit/config.yaml

USER runner
WORKDIR /home/runner

# A hook is used from here when its repo and rev match the config of the repo being checked
RUN dir="$(mktemp -d)"; \
  git init -q "${dir}"; \
  cd "${dir}" || exit 1; \
  PIP_NO_CACHE_DIR=1 pre-commit install-hooks --config /opt/pre-commit/config.yaml; \
  rm -rf "${dir}"
