#!/usr/bin/env bash
# Collect pprof profiles from a running server.
# Usage: ./scripts/profile.sh [base_url]
set -e

BASE_URL="${1:-http://localhost:8080}"
OUT_DIR="profiling"
mkdir -p "$OUT_DIR"

echo "--- CPU profile (30s) ---"
curl -s "$BASE_URL/debug/pprof/profile?seconds=30" > "$OUT_DIR/cpu.pprof"
echo "saved $OUT_DIR/cpu.pprof"
echo "view: go tool pprof -http=:8081 $OUT_DIR/cpu.pprof"

echo ""
echo "--- Heap profile ---"
curl -s "$BASE_URL/debug/pprof/heap" > "$OUT_DIR/heap.pprof"
echo "saved $OUT_DIR/heap.pprof"
echo "view: go tool pprof -http=:8082 $OUT_DIR/heap.pprof"

echo ""
echo "--- Trace (5s) ---"
curl -s "$BASE_URL/debug/pprof/trace?seconds=5" > "$OUT_DIR/trace.out"
echo "saved $OUT_DIR/trace.out"
echo "view: go tool trace $OUT_DIR/trace.out"

echo ""
echo "--- Goroutine snapshot ---"
curl -s "$BASE_URL/debug/pprof/goroutine?debug=1" > "$OUT_DIR/goroutines.txt"
echo "saved $OUT_DIR/goroutines.txt"
