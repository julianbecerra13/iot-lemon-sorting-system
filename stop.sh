#!/usr/bin/env bash
set -e

cd "$(dirname "$0")"

echo "Deteniendo contenedores..."
docker compose down
echo "Listo."
