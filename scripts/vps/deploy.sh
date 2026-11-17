#!/bin/sh
set -eu
old_image=$(sudo docker image inspect -f '{{.Id}}' tepati-api:latest 2>/dev/null || true)
gunzip | sudo docker load -q
sudo /srv/tepati/jalankan-api.sh "$old_image"
