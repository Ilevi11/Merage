#!/usr/bin/env bash
set -euo pipefail
if (( $# < 2 )); then
  printf 'Usage: %s DATA_DIR OUTDIR|--apply [MODEL_DDS...]\n' "$0" >&2
  exit 2
fi
data=$(realpath -- "$1")
output=$2
if [[ "$output" != --apply ]]; then
  output=$(realpath -m -- "$output")
fi
shift 2
cd "$(dirname "$0")/.."
source tools/go-env.sh
exec go run ./cmd/assets -data "$data" complete-model-mips "$output" "$@"
