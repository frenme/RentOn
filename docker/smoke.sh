#!/bin/sh
set -eu

base="${BASE:-http://127.0.0.1:${PORT:-8080}}"

post() {
  curl -fsS -X POST -H 'Content-Type: application/json' -d "$2" "$base$1"
}

field() {
  sed -n "s/.*\"$1\":\"\([^\"]*\)\".*/\1/p"
}

landlord=$(post /api/landlords '{"name":"Smoke Landlord"}' | field id)
tenant=$(post /api/tenants '{"name":"Smoke Tenant"}' | field id)
listing=$(post /api/listings "{\"landlordId\":\"$landlord\",\"title\":\"Smoke flat\",\"city\":\"Paphos\",\"street\":\"Harbour\",\"kind\":\"Flat\",\"rooms\":2,\"floor\":1,\"rent\":700,\"furnished\":true,\"about\":\"\"}" | field id)
request=$(post /api/requests "{\"tenantId\":\"$tenant\",\"listingId\":\"$listing\",\"note\":\"\",\"moveIn\":\"September\"}" | field id)
post /api/requests/decide "{\"requestId\":\"$request\",\"landlordId\":\"$landlord\",\"accept\":true}" >/dev/null

for _ in 1 2 3 4 5 6 7 8 9 10; do
  if curl -fsS "$base/api/notifications?person=$tenant" | grep -q 'was accepted'; then
    echo "ok: request accepted and the tenant was told"
    exit 0
  fi
  sleep 1
done
echo "the notification did not arrive" >&2
exit 1
