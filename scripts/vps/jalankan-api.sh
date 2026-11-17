#!/bin/sh
set -eu
cd /srv/tepati
old_image="${1:-}"
docker compose run --rm --entrypoint /app/migrate api
docker compose up -d api
new_image=$(docker image inspect -f '{{.Id}}' tepati-api:latest)
if [ -n "$old_image" ] && [ "$old_image" != "$new_image" ]; then
  docker rmi "$old_image" >/dev/null 2>&1 || true
fi
for attempt in 1 2 3 4 5 6 7 8 9 10; do
  if docker run --rm --network deploy_default curlimages/curl:latest -fsS http://tepati-api:8081/health; then
    echo
    echo "$(date -Is) API $new_image sehat"
    exit 0
  fi
  sleep 3
done
echo "$(date -Is) API tidak sehat setelah deploy" >&2
exit 1
