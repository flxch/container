#!/usr/bin/env bash

set -Eeuo pipefail

usage() {
    cat <<'EOF'
Usage: ./compare_benchmarks.sh <baseline-run-or-bench.txt> <new-run-or-bench.txt>

Arguments may be run directories created by run_benchmarks.sh or direct paths
to raw go test benchmark output. Requires benchstat:
  go install golang.org/x/perf/cmd/benchstat@latest
EOF
}

if [[ ${1:-} == "-h" || ${1:-} == "--help" ]]; then
    usage
    exit 0
fi

if [[ $# -ne 2 ]]; then
    usage >&2
    exit 2
fi

resolve_bench_file() {
    if [[ -d $1 ]]; then
        printf '%s/bench.txt\n' "${1%/}"
    else
        printf '%s\n' "$1"
    fi
}

baseline=$(resolve_bench_file "$1")
current=$(resolve_bench_file "$2")

for file in "$baseline" "$current"; do
    if [[ ! -f $file ]]; then
        printf 'Benchmark output not found: %s\n' "$file" >&2
        exit 2
    fi
done

if ! command -v benchstat >/dev/null 2>&1; then
    printf 'benchstat is required to compare results.\n' >&2
    printf 'Install it with: go install golang.org/x/perf/cmd/benchstat@latest\n' >&2
    exit 127
fi

print_metadata() {
    local path=$1
    local metadata
    if [[ -d $path ]]; then
        metadata="${path%/}/metadata.txt"
        if [[ -f $metadata ]]; then
            printf '\n--- %s ---\n' "$metadata"
            grep -E '^(Label|Started UTC|Go version|Commit|Branch|Host|Kernel|CPU|Benchmark settings):' "$metadata" || true
            sed -n '/^Go environment:/,/^GOMAXPROCS:/p' "$metadata"
        fi
    fi
}

print_metadata "$1"
print_metadata "$2"

printf '\n--- benchstat ---\n'
benchstat "$baseline" "$current"
