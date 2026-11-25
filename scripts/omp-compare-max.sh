#!/bin/sh
# Version 2 only. Preserve v1 controls and results unchanged.
set -eu
exec "${0%/*}/omp-agent-max.mjs" --reasoning "$@"
