#!/usr/bin/env bash
set -euo pipefail

# Directory of this script (the repository root), so it works from any working directory.
DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

chmod +x "$DIR/deployment/kind/apply.sh" "$DIR/build-image.sh"
"$DIR/deployment/kind/apply.sh"
"$DIR/build-image.sh"
