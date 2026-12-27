#!/usr/bin/env bash
# Prints the version of this repository. Called by the build script of the trezo repository.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
cat VERSION
