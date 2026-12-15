#!/usr/bin/env bash
#
# Builds every Lambda in cmd/ for the provided.al2023 runtime.
#
# Each function needs its own binary named "bootstrap", so they go into
# build/<function>/bootstrap - one directory each, named after the cmd folder.
# Terraform zips these binaries but never compiles them, so run this before
# every terraform apply.
#
# Usage: ./build.sh

set -euo pipefail

cd "$(dirname "$0")"

# The Go version in go.mod, on my laptop and in CI alike, so both build the
# same binaries. The first time, Go downloads that version.
GOTOOLCHAIN="go$(go list -m -f '{{.GoVersion}}')"
export GOTOOLCHAIN

rm -rf build

for dir in cmd/*/; do
	name=$(basename "$dir")

	# The recommendations HTTP server is built separately for Docker.
	# The Dockerfile compiles the recommendations server.
	if [[ "$name" == "recommendations" ]]; then
		continue
	fi

	# -buildvcs=false: no commit id in the binary. -trimpath: no folder paths.
	# Without them, every commit changes every binary, and every Lambda redeploys.
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 \
		go build -buildvcs=false -trimpath -o "build/$name/bootstrap" "./$dir"

	# The start of its hash, to compare my build with CI's.
	echo "built build/$name/bootstrap $(sha256sum "build/$name/bootstrap" | cut -c1-12)"
done
