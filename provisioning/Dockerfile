# MMN flasher for self-hosting (Netol Docker Swarm or any Docker host).
# Same code as the Cloudflare Worker; storage is a directory (DATA_DIR).
FROM node:22-alpine
LABEL org.opencontainers.image.source=https://github.com/mishmesh-network/net \
      org.opencontainers.image.description="MishMesh Network web flasher" \
      org.opencontainers.image.licenses=AGPL-3.0-or-later
WORKDIR /app
COPY worker/package.json worker/server-node.mjs ./worker/
COPY worker/src ./worker/src
RUN mkdir -p /data && chown node:node /data
COPY web ./web
ENV PORT=8080 DATA_DIR=/data WEB_DIR=/app/web NODE_ENV=production
USER node
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s CMD wget -qO- http://127.0.0.1:8080/healthz >/dev/null || exit 1
CMD ["node", "worker/server-node.mjs"]
