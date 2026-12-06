#!/usr/bin/env bash
# Task 34.4 driver: restores a saved meta dir before every run and measures
# the four 34.3 NFT-1 shapes through the patched rssprobe.
#   PROBE=… BIN=… VER=… measure.sh setup
#   PROBE=… BIN=… VER=… measure.sh run SUFFIX [--n N] [--shapes LIST] [--tick 250ms|100ms] [--no-pprof] [--env KV]…
set -euo pipefail

WS=/var/tmp/dcfh-t33
TREE=$WS/synth/tree
META=$TREE/.dcfh
FRESH_IDX=569792080 # synth/save-fresh/main.idx (34.3 NFT-1)
CLEAN_IDX=568077816 # synth/save-clean/main.idx (51cfeb35 build)

die() {
	echo "measure.sh: $*" >&2
	exit 1
}

check_file() { # name value: absolute, not a symlink, a regular file we own
	[[ $2 == /* ]] || die "$1 must be absolute"
	[[ ! -L $2 && -f $2 && -O $2 ]] || die "$1 must be a regular file owned by us, not a symlink"
}

check_env() {
	[[ -n ${PROBE:-} && -n ${BIN:-} && -n ${VER:-} ]] || die "PROBE, BIN and VER are required"
	check_file PROBE "$PROBE"
	check_file BIN "$BIN"
	[[ $VER == *d51a0f33* ]] || die "VER must name the d51a0f33 baseline"
}

probe_run() { # label cmd [extra…]
	local label=$1 cmd=$2
	shift 2
	"$PROBE" run --bin "$BIN" --want-version "$VER" --cmd "$cmd" --label "$label" \
		--meta "$META" --root "$TREE" "$@"
}

last_run() { # label → newest run dir
	local runs=("$WS/runs/$1"/r[0-9][0-9])
	[[ -d ${runs[-1]} ]] || die "no run dir for $1"
	printf '%s\n' "${runs[-1]}"
}

within_1pc() { # got want
	local d=$(($1 - $2))
	((d < 0)) && d=$((-d))
	((d * 100 <= $2))
}

cmd_setup() {
	"$PROBE" metasave fresh "$WS/synth/save-fresh"
	"$PROBE" initmeta --bin "$BIN" --want-version "$VER" "$META" "$TREE"
	"$PROBE" metasave init "$META"
	"$PROBE" metarestore init "$META"
	probe_run setup-clean update --tick 250ms
	local rd valid code size
	rd=$(last_run setup-clean)
	valid=$(jq -r .valid "$rd/meta.json")
	code=$(jq -r .exit_code "$rd/meta.json")
	size=$(jq -r .main_idx_size "$rd/meta.json")
	[[ $valid == true && $code == 0 ]] || die "setup-clean invalid (valid=$valid exit=$code): $rd"
	within_1pc "$size" "$CLEAN_IDX" || die "setup-clean main.idx $size not within 1% of $CLEAN_IDX"
	"$PROBE" metasave clean "$META"
	size=$(stat -c %s "$WS/saves/fresh/data/main.idx")
	[[ $size == "$FRESH_IDX" ]] || die "saves/fresh main.idx is $size, want $FRESH_IDX"
	echo "setup done"
}

cmd_run() {
	[[ $# -ge 1 ]] || die "run needs a SUFFIX"
	local suffix=$1
	shift
	[[ $suffix =~ ^[a-z0-9-]+$ ]] || die "bad suffix $suffix"
	local n=3 shapes=fresh,incr,status10,statusclean tick=250ms nopprof=() envs=() seen_gogc='' seen_lim=''
	while [[ $# -gt 0 ]]; do
		case $1 in
		--n)
			[[ ${2:-} =~ ^[1-9]$ ]] || die "--n must be 1-9"
			n=$2
			shift 2
			;;
		--shapes)
			shapes=${2:-}
			shift 2
			;;
		--tick)
			[[ ${2:-} == 250ms || ${2:-} == 100ms ]] || die "--tick must be 250ms or 100ms"
			tick=$2
			shift 2
			;;
		--no-pprof)
			nopprof=(--no-pprof)
			shift
			;;
		--env)
			local kv=${2:-}
			if [[ $kv =~ ^GOGC=[0-9]+$ ]]; then
				[[ -z $seen_gogc ]] || die "GOGC given twice"
				seen_gogc=1
			elif [[ $kv =~ ^GOMEMLIMIT=[0-9]+MiB$ ]]; then
				[[ -z $seen_lim ]] || die "GOMEMLIMIT given twice"
				seen_lim=1
			else
				die "--env accepts only GOGC=N or GOMEMLIMIT=NMiB"
			fi
			envs+=(--env "$kv")
			shift 2
			;;
		*) die "unknown argument $1" ;;
		esac
	done
	local list=() s
	IFS=, read -r -a list <<<"$shapes"
	[[ ${#list[@]} -gt 0 ]] || die "empty --shapes"
	for s in "${list[@]}"; do
		case $s in
		fresh | incr | status10 | statusclean) ;;
		*) die "unknown shape $s" ;;
		esac
		[[ ! -e $WS/runs/$s-$suffix ]] || die "suffix $suffix already used for $s"
	done
	local i
	for ((i = 1; i <= n; i++)); do
		for s in "${list[@]}"; do
			local common=(--tick "$tick" "${nopprof[@]}" "${envs[@]}")
			case $s in
			fresh)
				"$PROBE" metarestore init "$META"
				probe_run "$s-$suffix" update "${common[@]}"
				;;
			incr)
				"$PROBE" metarestore fresh "$META"
				probe_run "$s-$suffix" update "${common[@]}" --save fresh --expect-changes "$WS/synth/mutate.json"
				;;
			status10)
				"$PROBE" metarestore fresh "$META"
				probe_run "$s-$suffix" status "${common[@]}" --expect-cache-write
				;;
			statusclean)
				"$PROBE" metarestore clean "$META"
				probe_run "$s-$suffix" status "${common[@]}"
				;;
			esac
		done
	done
}

check_env
case ${1:-} in
setup) cmd_setup ;;
run)
	shift
	cmd_run "$@"
	;;
*) die "usage: measure.sh setup | run SUFFIX [options]" ;;
esac
