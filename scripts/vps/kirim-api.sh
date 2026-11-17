#!/bin/sh
set -eu
: "${TEPATI_VPS:?isi TEPATI_VPS, misalnya ubuntu@203.0.113.10}"
: "${TEPATI_VPS_KEY:?isi TEPATI_VPS_KEY dengan path kunci SSH deploy}"
repo_root=$(git rev-parse --show-toplevel)
docker build -q -t tepati-api:latest "$repo_root/api"
docker save tepati-api:latest | gzip | ssh -i "$TEPATI_VPS_KEY" -o BatchMode=yes "$TEPATI_VPS" /srv/tepati/deploy.sh
