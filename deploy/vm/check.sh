#!/bin/sh
set -eu
for port in 9091 9092 9093; do
  curl -fsS --retry 30 --retry-connrefused --retry-delay 1 --retry-max-time 60 --max-time 10 "http://127.0.0.1:$port/metrics" > /dev/null
done
curl -fsS --retry 30 --retry-connrefused --retry-delay 1 --retry-max-time 60 --max-time 10 http://127.0.0.1:8090/.well-known/oauth-authorization-server > /dev/null
for port in 8080 8081; do
  curl -fsS --retry 30 --retry-connrefused --retry-delay 1 --retry-max-time 60 --max-time 10 "http://127.0.0.1:$port/D1/Platform/Destiny/SearchDestinyPlayer/2/deployment-probe/" > /dev/null
done
printf 'Account discovery, both APIs, and all service metrics respond.\n'
