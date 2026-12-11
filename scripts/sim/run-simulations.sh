#!/usr/bin/env bash
# Run the deterministic PoS simulation and short fuzz campaigns, writing
# reproducible logs and checksums to an evidence directory.
set -euo pipefail

root=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
out=${1:-"$root/docs/evidence/$(date -u +%Y-%m-%d)-simulation"}
case "$out" in
/*) ;;
*) out="$root/$out" ;;
esac
fuzztime=${FUZZTIME:-5s}
mkdir -p "$out"
cd "$root/node"

{
	echo "git_sha=$(git -C "$root" rev-parse HEAD)"
	echo "go_version=$(go version)"
	echo "date_utc=$(date -u +%Y-%m-%dT%H:%M:%SZ)"
	echo "fuzztime=$fuzztime"
} >"$out/environment.txt"

run() {
	local name=$1
	shift
	echo "== $name: $* =="
	if "$@" >"$out/$name.txt" 2>&1; then
		echo "EXIT=0" >>"$out/$name.txt"
	else
		local code=$?
		echo "EXIT=$code" >>"$out/$name.txt"
		cat "$out/$name.txt"
		return "$code"
	fi
}

run go-vet go vet ./...
run go-test go test ./... -count=1
run simulation go test ./internal/ledger -run 'TestDeterministicPoSSimulation|TestPoSSimulationLargeValidatorSet|TestSimulation|TestAcceleratedPoSSimulationLongRun' -v -count=1
run fuzz-seeds go test ./... -run '^Fuzz' -count=1

for target in FuzzDecodeSignedTx FuzzDecodeState FuzzMigrateStateBytes FuzzValidateStakingParams FuzzVestedAmount; do
	run "fuzz-$target" go test ./internal/ledger -run=^$ -fuzz="^${target}$" -fuzztime="$fuzztime"
done
run fuzz-FuzzAppState go test ./internal/genesis -run=^$ -fuzz='^FuzzAppState$' -fuzztime="$fuzztime"
run fuzz-FuzzDecodeManifest go test ./internal/mainnet -run=^$ -fuzz='^FuzzDecodeManifest$' -fuzztime="$fuzztime"
run fuzz-FuzzDecodeTrustSet go test ./internal/mainnet -run=^$ -fuzz='^FuzzDecodeTrustSet$' -fuzztime="$fuzztime"
run fuzz-FuzzCheckpointValidate go test ./internal/checkpoint -run=^$ -fuzz='^FuzzCheckpointValidate$' -fuzztime="$fuzztime"
run fuzz-FuzzPolicyValidate go test ./internal/lightclient -run=^$ -fuzz='^FuzzPolicyValidate$' -fuzztime="$fuzztime"

(
	cd "$out"
	sha256sum ./*.txt >SHA256SUMS
)
echo "evidence written to $out"
