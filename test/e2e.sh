#!/bin/sh
# e2e test runner — exercises the image ./build.sh produces. It never builds
# the image itself.
#
#   ./build.sh && sh test/e2e.sh
#
# E2E_IMAGE overrides the image (default: the NOTICE slug with a :test tag).
# E2E_UPDATE=1 rewrites testdata/golden/*.html from container output.
set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
cd "$ROOT"

SLUG=$(sed -n 's/^Goldmark Plugin: //p' ./NOTICE)
IMAGE="${E2E_IMAGE:-${SLUG}:test}"
TMP=$(mktemp -d /tmp/goldmark-formish-e2e-XXXXXX)
cleanup() { rm -rf "$TMP" 2>/dev/null || true; }
trap cleanup EXIT

FAIL_COUNT=0

check_file() {
	DESC=$1
	FIXTURE=$2
	EXPECTED="testdata/golden/${FIXTURE}.html"
	timeout 60 docker run --rm -i "$IMAGE" < "testdata/input/${FIXTURE}.formish" > "$TMP/body"
	if [ "${E2E_UPDATE:-0}" = "1" ]; then
		mkdir -p "$(dirname "$EXPECTED")"
		cp "$TMP/body" "$EXPECTED"
		pass "updated $DESC"
		return
	fi
	if cmp -s "$EXPECTED" "$TMP/body"; then
		pass "$DESC"
	else
		fail "$DESC" "body differs from golden/${FIXTURE}.html"
	fi
}

pass() {
	printf '  PASS: %s\n' "$1"
}

fail() {
	FAIL_COUNT=$((FAIL_COUNT + 1))
	printf '  FAIL: %s\n' "$1"
	if [ "$#" -gt 1 ]; then
		printf '    %s\n' "$2"
	fi
}

timeout 20 docker image inspect "$IMAGE" >/dev/null 2>&1 || {
	echo "test/e2e.sh: image $IMAGE not found; run ./build.sh first" >&2
	exit 1
}

echo ""
echo "=== goldmark-formish e2e (image: $IMAGE) ==="

for f in testdata/input/*.formish; do
	stem=$(basename "$f" .formish)
	check_file "$stem" "$stem"
done

echo ""
echo "=============================================="
printf '  PASS: %d  FAIL: %d\n' "$((FAIL_COUNT))" "$FAIL_COUNT"
echo "=============================================="
if [ "$FAIL_COUNT" -ne 0 ]; then
	exit 1
fi
