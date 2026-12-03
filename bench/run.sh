#!/usr/bin/env bash
# Runs each scenario against each app, one at a time, on a freshly seeded database.
set -euo pipefail
cd "$(dirname "$0")"

APPS=${APPS:-"go php"}
SCENARIOS=${SCENARIOS:-"list show login create review"}
VUS=${VUS:-50}
DURATION=${DURATION:-30s}
WARMUP=${WARMUP:-10s}

internal_url() {
    case $1 in
        go) echo http://go:8000 ;;
        php) echo http://php:80 ;;
    esac
}

host_url() {
    case $1 in
        go) echo http://127.0.0.1:8001 ;;
        php) echo http://127.0.0.1:8002 ;;
    esac
}

# Production Go only answers requests for its APP_URL host.
host() {
    internal_url "$1" | sed 's#^http://##'
}

mysql() {
    docker compose exec -T mysql mysql -uroot -proot "$@" 2>/dev/null
}

reset_database() {
    case $1 in
        go) docker compose exec -T go /srv/app migrate:fresh --force ;;
        php) docker compose exec -T php php artisan migrate:fresh --force ;;
    esac >/dev/null 2>&1

    mysql "bench_$1" < seed/seed.sql
    if [ "$2" = review ]; then
        mysql "bench_$1" < seed/review-targets.sql
    fi
}

wait_until_up() {
    for _ in $(seq 1 60); do
        curl -sf -H "Host: $(host "$1")" "$(host_url "$1")/up" >/dev/null && return
        sleep 1
    done
    echo "$1 did not start" >&2
    exit 1
}

# Logged in before the run so bcrypt stays out of the create scenario's numbers.
tokens() {
    for user in $(seq 1 10); do
        curl -sf -H "Host: $(host "$1")" "$(host_url "$1")/api/login" \
            -H 'Content-Type: application/json' -H 'Accept: application/json' \
            -d "{\"email\":\"user$user@bench.test\",\"password\":\"password\"}" | jq -r .access_token
    done | paste -sd, -
}

k6() {
    docker compose run --rm -T k6 run --quiet --no-usage-report \
        -e APP="$1" -e SCENARIO="$2" -e BASE_URL="$(internal_url "$1")" -e VUS="$VUS" "${@:3}" \
        /scripts/bench.js
}

mkdir -p results
docker compose build --quiet go php
docker compose up -d --wait --quiet-pull mysql go php

for app in $APPS; do
    wait_until_up "$app"

    for scenario in $SCENARIOS; do
        reset_database "$app" "$scenario"
        k6 "$app" show -e DURATION="$WARMUP" -e WARMUP=1

        extra=()
        if [ "$scenario" = create ]; then
            extra=(-e TOKENS="$(tokens "$app")")
        fi

        k6 "$app" "$scenario" -e DURATION="$DURATION" ${extra[@]+"${extra[@]}"}
    done
done

echo
{
    echo "SCENARIO APP REQ/S P50(ms) P95(ms) P99(ms) FAILED"
    for scenario in $SCENARIOS; do
        for app in $APPS; do
            jq -r '[.scenario, .app, (.rps | floor), (.p50 * 10 | round / 10), (.p95 * 10 | round / 10), (.p99 * 10 | round / 10), "\(.failed * 100 | floor)%"] | join(" ")' \
                "results/$app-$scenario.json"
        done
    done
} | column -t
