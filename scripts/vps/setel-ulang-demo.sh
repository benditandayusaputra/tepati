#!/bin/sh
set -eu
cd /srv/apps/tepati
exec 9>/run/deploy-tepati.lock; flock 9
trap "docker compose start tepati-api" EXIT
docker compose stop tepati-api
rm -rf data/files.lama
[ ! -d data/files ] || mv data/files data/files.lama
install -d -o 65532 -g 65532 data/files
seed() { docker compose run --rm --no-deps -T -e DEMO_RESET_ALLOWED=true tepati-api demo; }
seed || seed
rm -rf data/files.lama
echo "$(date -Is) data demo selesai disetel ulang"
