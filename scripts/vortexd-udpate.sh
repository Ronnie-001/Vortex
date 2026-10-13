#!/bin/sh

echo "[IMAGE UPDATE] building docker image"
docker build --file ./internal/configs/docker/vortexd/Dockerfile --tag vortexd .
sleep 0.75

echo "[IMAGE UPDATE] untagging previous docker image"
docker image rm ronnie178/vortexd:latest
sleep 1

echo "[IMAGE UPDATE] tagging new docker image"
docker image tag vortexd:latest ronnie178/vortexd:latest
sleep 0.75

echo "[IMAGE UPDATE] propagating change to nodes"
kind load docker-image ronnie178/vortexd:latest --name vortex-cluster
