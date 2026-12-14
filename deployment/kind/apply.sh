#!/usr/bin/env bash
set -euo pipefail

# apply the manitests from this repo - DEV only!
kubectl --context kind-mi apply -f deployment.yaml
kubectl --context kind-mi apply -f http-route.yaml
kubectl --context kind-mi apply -f service.yaml
