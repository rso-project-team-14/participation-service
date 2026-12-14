#!/usr/bin/env bash
set -euo pipefail

# Directory of this script, so it works from any working directory.
DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

# apply the manitests from this repo - DEV only!
kubectl --context kind-mi apply -f "$DIR/deployment.yaml"
kubectl --context kind-mi apply -f "$DIR/http-route.yaml"
kubectl --context kind-mi apply -f "$DIR/service.yaml"
