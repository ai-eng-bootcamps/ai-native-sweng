#!/usr/bin/env bash
# Seed the Module 0 and Module 1 demonstration state into a running bookit.
#
# Creates one resource, a Monday 09:00-17:00 UTC availability window, and four
# non-overlapping one-hour reservations inside it - the starting state both
# modules' demonstrations and labs assume.
#
# The service must already be running. From the target clone:
#     go run ./cmd/bookit        # listens on :8080
#
# Start from an empty database, or the counts will be wrong: bookit.db is
# gitignored, so a target reset restores tracked files but leaves it in place.
#     rm -f workspace/ai-native-sweng-bookit/bookit.db*
#
# Usage: scripts/seed-m00-demo.sh [base-url]        (default http://localhost:8080)

set -euo pipefail

BASE="${1:-http://localhost:8080}"

# 2026-07-06 is a Monday, and weekday 1 is Monday, so these reservations fall
# inside the window. A reservation outside it is rejected with HTTP 409
# slot_unavailable; an unknown field is rejected with HTTP 400.
DAY="2026-07-06"
HOLDER="ada@example.com"

post() {
	local method="$1" path="$2" body="$3" expect="$4"
	local code
	code=$(curl -s -o /dev/null -w '%{http_code}' -X "$method" "$BASE$path" -d "$body")
	if [ "$code" != "$expect" ]; then
		echo "FAILED  $method $path -> HTTP $code (expected $expect)" >&2
		echo "        body: $body" >&2
		exit 1
	fi
	echo "  ok  $method $path -> $code"
}

echo "Seeding $BASE"

post POST /resources \
	'{"name":"Court 1","type":"court","capacity":4}' 201

post PUT /resources/1/availability \
	'{"weekly":[{"weekday":1,"start":"09:00","end":"17:00"}],"closures":[]}' 200

for hour in 09 10 11 12; do
	next=$((10#$hour + 1))
	post POST /reservations \
		"{\"resource_id\":1,\"start\":\"${DAY}T${hour}:00:00Z\",\"end\":\"${DAY}T$(printf '%02d' "$next"):00:00Z\",\"holder_email\":\"${HOLDER}\"}" \
		201
done

echo
echo "Seeded: 1 resource, 1 weekly window, 4 reservations."
echo "Check the reported symptom with:"
echo "  curl -s '$BASE/reservations?page=1&per_page=2'"
echo "Expect total 4 with fewer items than per_page - the defect the module studies."
