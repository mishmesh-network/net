#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
# Deploy or update the MMN flasher on the Netol Docker Swarm.
# Run on a Swarm manager node:  TAG=latest sh deploy.sh
set -eu
DATA=${DATA:-/mnt/gv1/flash.mishmesh.network}
TAG=${TAG:-latest}
here=$(cd "$(dirname "$0")" && pwd)

mkdir -p "$DATA"
chown 1000:1000 "$DATA"     # the container runs as user "node" (uid 1000)
chmod 700 "$DATA"           # encrypted drops live here; nobody else needs to read them

docker network inspect PROXY_NETOL_PROD >/dev/null
docker pull "ghcr.io/mishmesh-network/mmn-flasher:$TAG"
TAG=$TAG docker stack deploy --with-registry-auth --prune -c "$here/stack.yml" mmn-flasher
docker service ls --filter name=mmn-flasher_flasher
