#!/usr/bin/env bash
# Compute the integrity checksum of the lib-common library chart.
#
#   ./scripts/lib-common-checksum.sh            # print the current checksum
#   ./scripts/lib-common-checksum.sh --verify   # compare against helm/lib-common/.checksum
set -euo pipefail

CHART_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../helm/lib-common" && pwd)"
CHECKSUM_FILE="$CHART_DIR/.checksum"

checksum() {
  cd "$CHART_DIR"
  find . -type f \( -name "*.yaml" -o -name "*.tpl" \) -exec sha256sum {} \; |
    sort | sha256sum | awk '{print $1}'
}

actual="$(checksum)"

if [[ "${1:-}" != "--verify" ]]; then
  echo "$actual"
  exit 0
fi

expected="$(grep -v '^#' "$CHECKSUM_FILE" | tail -1)"
if [[ "$actual" != "$expected" ]]; then
  {
    echo "Error: lib-common chart has been modified!"
    echo "Expected: $expected"
    echo "Actual: $actual"
    echo "If the change is intentional, update $CHECKSUM_FILE with the actual value."
  } >&2
  exit 1
fi
echo "lib-common integrity verified"
