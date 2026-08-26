#!/usr/bin/env sh
set -eu
docker build -f benzhi.Dockerfile -t biopressure:local .
