#!/usr/bin/env bash
set -euo pipefail

# Directory of this script (the repository root), so it works from any working directory.
DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

NAME=participation
TAG=dev-$(date +%s)
docker build --target production -t $NAME:$TAG "$DIR"
kind load docker-image $NAME:$TAG --name=mi
echo image: $NAME:$TAG

kubectl --context kind-mi set image deployment/participation participation=$NAME:$TAG
# this step should be included if you only want to change the state in the cluster but not in the manifests 
# for a persistent change, change the tag in the manifest and run 
# kubectl --context kind-mi apply -f deployment/kind/deployment.yaml
