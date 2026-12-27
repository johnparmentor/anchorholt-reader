#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
set -euo pipefail
d=$(mktemp -d)
cid=
cleanup() {
  if [[ -n "$cid" ]]; then docker rm -f "$cid" >/dev/null; fi
  rm -rf -- "$d"
}
trap cleanup EXIT
mkdir "$d/book" "$d/socket" "$d/image"
chmod 733 "$d/socket"
cp reader Containerfile "$d/image/"
chmod 555 "$d/image/reader"
printf '%s' '{"Tag":"v1.0.0","Commit":"1234567890123456789012345678901234567890","Readme":"<script>","Guide":"start","Host":"{}","Candidate":"{}"}' > "$d/book/current.json"
chmod 644 "$d/book/current.json"
docker build --network=none --pull=false -f "$d/image/Containerfile" -t reader:check "$d/image"
cid=$(docker run -d --network=none --cap-drop ALL --security-opt no-new-privileges --read-only --memory=128m --pids-limit=16 --cpus=0.25 -v "$d/book:/book:ro" -v "$d/socket:/endpoint:rw" reader:check)
for i in {1..40}; do
  [[ -S "$d/socket/http.sock" ]] && break
  sleep .25
done
probe() { curl -q --noproxy '*' -fsS --max-time 3 --unix-socket "$d/socket/http.sock" "http://localhost/$1"; }
test "$(probe ready)" = "$(sha256sum "$d/book/current.json" | cut -d' ' -f1)"
probe '' | grep -Fq '&lt;script&gt;'
