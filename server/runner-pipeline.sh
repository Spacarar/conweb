#!/usr/bin/env bash
set -euo pipefail

# Trap Ctrl+C so pressing it once kills the whole script, not just the current run
trap 'echo -e "\nAborted by user."; exit 130' INT

# Positional arguments with defaults:
# $1: Number of runner executions per cycle (default 5)
# $2: Number of total cycles to repeat (default 1)
RUNS_PER_CYCLE="${1:-5}"
TOTAL_CYCLES="${2:-1}"

echo "=========================================="
echo "Starting Conway Pipeline"
echo "  - Runner passes per cycle: ${RUNS_PER_CYCLE}"
echo "  - Total cycles:            ${TOTAL_CYCLES}"
echo "  - Total runs planned:      $(( RUNS_PER_CYCLE * TOTAL_CYCLES )) runner, ${TOTAL_CYCLES} prune"
echo "=========================================="

for ((c = 1; c <= TOTAL_CYCLES; c++)); do
    echo -e "\n>>> Starting Cycle ${c}/${TOTAL_CYCLES}"

    for ((r = 1; r <= RUNS_PER_CYCLE; r++)); do
        echo -e "\n[Cycle ${c}/${TOTAL_CYCLES}] Running runner (${r}/${RUNS_PER_CYCLE})..."
        go run ./cmd/runner
    done

    echo -e "\n[Cycle ${c}/${TOTAL_CYCLES}] Running pruner..."
    go run ./cmd/prune
done

echo -e "\n=========================================="
echo "All cycles completed successfully!"
echo "=========================================="
