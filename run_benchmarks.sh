#!/usr/bin/env bash

set -Eeuo pipefail

ROOT=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)

usage() {
    cat <<'EOF'
Usage: ./run_benchmarks.sh [label]

Runs every Go benchmark in the module and saves its raw output and machine
metadata under benchmark-results/<label>-<timestamp>/.

Configuration is available through environment variables:
  COUNT=5          Number of repeated benchmark samples
  BENCHTIME=1s     Duration per benchmark sample (or e.g. 100x)
  CPU=1            Values passed to go test -cpu (e.g. 1 or 1,2,4)
  BENCH=.          Benchmark name regular expression
  BENCH_SEED=1     Seed used for deterministic benchmark fixtures
  RESULTS_DIR=...  Output directory (default: ./benchmark-results)

Example:
  COUNT=10 BENCHTIME=2s CPU=1 ./run_benchmarks.sh workstation
EOF
}

if [[ ${1:-} == "-h" || ${1:-} == "--help" ]]; then
    usage
    exit 0
fi

if [[ $# -gt 1 ]]; then
    usage >&2
    exit 2
fi

LABEL=${1:-$(hostname -s | tr -c 'A-Za-z0-9._-' '-')}
if [[ ! $LABEL =~ ^[A-Za-z0-9._-]+$ ]]; then
    printf 'Invalid label %q; use only letters, digits, dot, underscore, and hyphen.\n' "$LABEL" >&2
    exit 2
fi

COUNT=${COUNT:-5}
BENCHTIME=${BENCHTIME:-1s}
CPU=${CPU:-1}
BENCH=${BENCH:-.}
BENCH_SEED=${BENCH_SEED:-1}
RESULTS_DIR=${RESULTS_DIR:-"$ROOT/benchmark-results"}

if [[ -z $COUNT || -z $BENCHTIME || -z $CPU || -z $BENCH || -z $BENCH_SEED ]]; then
    printf 'COUNT, BENCHTIME, CPU, BENCH, and BENCH_SEED must not be empty.\n' >&2
    exit 2
fi
if [[ ! $BENCH_SEED =~ ^([0-9]+|0[xX][0-9A-Fa-f]+)$ ]]; then
    printf 'BENCH_SEED must be an unsigned decimal or hexadecimal integer.\n' >&2
    exit 2
fi

mkdir -p -- "$RESULTS_DIR"
RESULTS_DIR=$(cd -- "$RESULTS_DIR" && pwd)
RUN_DIR="$RESULTS_DIR/${LABEL}-$(date -u +%Y%m%dT%H%M%SZ)-$$"
mkdir -- "$RUN_DIR"

cd -- "$ROOT"

{
    printf 'Label: %s\n' "$LABEL"
    printf 'Started UTC: %s\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)"
    printf 'Go version: %s\n' "$(go version)"
    printf 'Commit: %s\n' "$(git rev-parse HEAD)"
    printf 'Branch: %s\n' "$(git branch --show-current)"
    printf 'Working tree:\n'
    git status --short --branch
    printf 'Host: %s\n' "$(hostname)"
    printf 'Kernel: %s\n' "$(uname -srmo)"
    if command -v lscpu >/dev/null 2>&1; then
        printf 'CPU: %s\n' "$(lscpu | awk -F: '/Model name/ {gsub(/^[ \t]+/, "", $2); print $2; exit}')"
    elif [[ -r /proc/cpuinfo ]]; then
        printf 'CPU: %s\n' "$(awk -F: '/model name/ {gsub(/^[ \t]+/, "", $2); print $2; exit}' /proc/cpuinfo)"
    fi
    printf 'Go environment:\n'
    go env GOOS GOARCH GOAMD64 CGO_ENABLED GOEXPERIMENT GOFLAGS GOTOOLCHAIN
    printf 'GOMAXPROCS: %s\n' "${GOMAXPROCS:-default}"
    printf 'Benchmark settings: count=%s benchtime=%s cpu=%s regex=%s seed=%s\n' \
        "$COUNT" "$BENCHTIME" "$CPU" "$BENCH" "$BENCH_SEED"
    printf 'Command: go test -p 1 ./... -run %q -bench %q -benchmem -count %q -benchtime %q -cpu %q\n' \
        '^$' "$BENCH" "$COUNT" "$BENCHTIME" "$CPU"
} >"$RUN_DIR/metadata.txt"

cp -- go.mod "$RUN_DIR/go.mod"
if [[ -f go.sum ]]; then
    cp -- go.sum "$RUN_DIR/go.sum"
fi

status=failed
record_status() {
    printf 'Status: %s\n' "$status" >>"$RUN_DIR/metadata.txt"
    if [[ $status == complete ]]; then
        printf 'Finished UTC: %s\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)" >>"$RUN_DIR/metadata.txt"
    fi
}
trap record_status EXIT

export BENCH_SEED
go test -p 1 ./... \
    -run '^$' \
    -bench "$BENCH" \
    -benchmem \
    -count "$COUNT" \
    -benchtime "$BENCHTIME" \
    -cpu "$CPU" 2>&1 | tee "$RUN_DIR/bench.txt"

status=complete
printf '\nBenchmark output: %s\nMetadata: %s\n' "$RUN_DIR/bench.txt" "$RUN_DIR/metadata.txt"
