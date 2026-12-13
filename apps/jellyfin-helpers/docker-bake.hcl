target "docker-metadata-action" {}

variable "APP" {
  default = "jellyfin-helpers"
}

variable "VERSION" {
  // renovate: datasource=pypi depName=yt-dlp versioning=pep440
  default = "2026.12.12"
}

variable "SOURCE" {
  default = "https://github.com/yt-dlp/yt-dlp"
}

group "default" {
  targets = ["image-local"]
}

target "image" {
  inherits = ["docker-metadata-action"]
  args = {
    VERSION = "${VERSION}"
  }
  labels = {
    "org.opencontainers.image.source" = "${SOURCE}"
  }
}

target "image-local" {
  inherits = ["image"]
  output = ["type=docker"]
  tags = ["${APP}:${VERSION}"]
}

target "image-all" {
  inherits = ["image"]
  platforms = [
    "linux/amd64",
    "linux/arm64"
  ]
}
