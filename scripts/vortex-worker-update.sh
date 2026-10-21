#!/bin/sh

echo "[IMAGE UPDATE] building docker image"
docker build --file ./internal/configs/docker/vortex-worker/Dockerfile --tag vortex-worker .
sleep 0.75

echo "[IMAGE UPDATE] untagging previous docker image"
docker image rm ronnie178/vortex-worker:latest
sleep 1

echo "[IMAGE UPDATE] tagging new docker image"
docker image tag vortex-worker:latest ronnie178/vortex-worker:latest
sleep 0.75

echo "[IMAGE UPDATE] propagating change to nodes"
kind load docker-image ronnie178/vortex-worker:latest --name vortex-cluster
