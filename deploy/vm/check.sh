#!/bin/sh
set -eu
metrics_ports='9092 9093'
api_ports='8081'
# Match the profiles used by the deployment helper's Compose invocation.
# This root-owned file contains deployment addresses/profile names, not secrets.
if [ -f /opt/ad-astra/config/deployment.env ]; then
  . /opt/ad-astra/config/deployment.env
fi
case ",${COMPOSE_PROFILES:-}," in
  *,live,*) metrics_ports="$metrics_ports 9091"; api_ports="$api_ports 8080" ;;
esac
for port in $metrics_ports; do
  curl -fsS --retry 30 --retry-connrefused --retry-delay 1 --retry-max-time 60 --max-time 10 "http://127.0.0.1:$port/metrics" > /dev/null
done
curl -fsS --retry 30 --retry-connrefused --retry-delay 1 --retry-max-time 60 --max-time 10 http://127.0.0.1:8090/.well-known/oauth-authorization-server > /dev/null
for port in $api_ports; do
  curl -fsS --retry 30 --retry-connrefused --retry-delay 1 --retry-max-time 60 --max-time 10 "http://127.0.0.1:$port/D1/Platform/Destiny/SearchDestinyPlayer/2/deployment-probe/" > /dev/null
done
printf 'Account discovery, enabled game APIs, and service metrics respond.\n'
