#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
# Deploy or update the MishMesh flasher on the Netol Swarm. Run on a manager node.
#   ./deploy.sh [TAG]     TAG = image tag from GHCR (default: latest)
set -eu
cd "$(dirname "$0")"
TAG="${1:-latest}"
DATA=/mnt/gv1/flash.mishmesh.network
if [ ! -d "$DATA" ]; then
	mkdir -p "$DATA"
	chown 1000:1000 "$DATA"
fi
docker network inspect PROXY_NETOL_PROD >/dev/null
TAG="$TAG" docker stack deploy --with-registry-auth --prune -c stack.yml mm-flasher
docker stack services mm-flasher
