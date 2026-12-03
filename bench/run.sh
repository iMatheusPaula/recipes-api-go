#!/usr/bin/env bash
# Runs each scenario against each app on a freshly seeded database, alternating the apps,
# RUNS times over, and prints the median of the runs.
set -euo pipefail
cd "$(dirname "$0")"

APPS=${APPS:-"go php"}
SCENARIOS=${SCENARIOS:-"list show login create review"}
RUNS=${RUNS:-3}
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
    docker compose exec -T -e MYSQL_PWD=root mysql mysql -uroot "$@"
}

migrate_fresh() {
    case $1 in
        go) docker compose exec -T go /srv/app migrate:fresh --force ;;
        php) docker compose exec -T php php artisan migrate:fresh --force ;;
    esac
}

reset_database() {
    local output
    if ! output=$(migrate_fresh "$1" 2>&1); then
        echo "$output" >&2
        exit 1
    fi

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
            -d "{\"email\":\"user$user@bench.test\",\"password\":\"password\"}" | jq -er .access_token
    done | paste -sd, -
}

k6() {
    docker compose run --rm -T k6 run --quiet --no-usage-report \
        -e APP="$1" -e SCENARIO="$2" -e BASE_URL="$(internal_url "$1")" -e VUS="$VUS" "${@:3}" \
        /scripts/bench.js
}

# Samples the CPU and memory of the app and of MySQL until it is stopped.
record_stats() {
    local containers
    containers="$(docker compose ps -q "$1") $(docker compose ps -q mysql)"
    while true; do
        # shellcheck disable=SC2086
        docker stats --no-stream --format '{{.Name}} {{.CPUPerc}} {{.MemUsage}}' $containers
    done
}

# Averages the samples into {"app_cpu", "app_mem" (peak, MiB), "mysql_cpu"}.
summarize_stats() {
    awk -v app="recipes-bench-$2-1" '
        function mib(v) { if (v ~ /GiB$/) return v * 1024; if (v ~ /KiB$/) return v / 1024; return v + 0 }
        { cpu = $2; sub(/%/, "", cpu) }
        $1 == app { app_cpu += cpu; app_n++; if (mib($3) > app_mem) app_mem = mib($3) }
        $1 ~ /mysql/ { mysql_cpu += cpu; mysql_n++ }
        END {
            printf "{\"app_cpu\": %.0f, \"app_mem\": %.0f, \"mysql_cpu\": %.0f}",
                app_n ? app_cpu / app_n : 0, app_mem, mysql_n ? mysql_cpu / mysql_n : 0
        }' "$1"
}

measure() {
    local app=$1 scenario=$2 run=$3
    local name="results/$app-$scenario-$run"

    reset_database "$app" "$scenario"
    k6 "$app" show -e DURATION="$WARMUP" -e WARMUP=1

    local extra=() tokens
    if [ "$scenario" = create ]; then
        tokens=$(tokens "$app")
        extra=(-e TOKENS="$tokens")
    fi

    record_stats "$app" > "$name.stats" &
    local recorder=$!
    k6 "$app" "$scenario" -e DURATION="$DURATION" -e OUT="/$name.json" ${extra[@]+"${extra[@]}"}
    pkill -P "$recorder" || true
    kill "$recorder"
    wait "$recorder" 2>/dev/null || true

    jq --argjson stats "$(summarize_stats "$name.stats" "$app")" '. + $stats' "$name.json" > "$name.tmp"
    mv "$name.tmp" "$name.json"
}

summary() {
    echo "Median of $RUNS run(s). Latencies in ms, measured with the server saturated."
    echo
    {
        echo "SCENARIO APP REQ/S RANGE P50 P95 P99 APP_CPU MYSQL_CPU APP_MEM FAILED"
        for scenario in $SCENARIOS; do
            for app in $APPS; do
                jq -sr '
                    def median: sort | .[(length - 1) / 2 | floor];
                    def ms: median | . * 10 | round / 10;
                    [
                        .[0].scenario, .[0].app,
                        (map(.rps) | median | floor),
                        "\(map(.rps) | min | floor)-\(map(.rps) | max | floor)",
                        (map(.p50) | ms), (map(.p95) | ms), (map(.p99) | ms),
                        "\(map(.app_cpu) | median)%", "\(map(.mysql_cpu) | median)%",
                        "\(map(.app_mem) | max)MiB",
                        "\(map(.failed) | max | . * 10000 | round / 100)%"
                    ] | join(" ")' results/"$app-$scenario"-*.json
            done
        done
    } | column -t
}

mkdir -p results
rm -f results/*

docker compose build --quiet go php
docker compose up -d --wait --quiet-pull mysql go php
for app in $APPS; do
    wait_until_up "$app"
done

for run in $(seq 1 "$RUNS"); do
    echo "== Run $run of $RUNS"
    for scenario in $SCENARIOS; do
        for app in $APPS; do
            measure "$app" "$scenario" "$run"
        done
    done
done

echo
summary

if [ "$(jq -s 'map(.failed) | max > 0' results/*.json)" = true ]; then
    echo
    echo "Some requests got an unexpected status: see the FAILED column." >&2
    exit 1
fi
