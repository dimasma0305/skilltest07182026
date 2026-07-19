#!/bin/sh
set -eu

case "${RSCTF_FLAG:-}" in
    *[![:space:]]*) ;;
    *)
        echo "RSCTF_FLAG is required" >&2
        exit 1
        ;;
esac

umask 077
printf '%s' "$RSCTF_FLAG" > /tmp/relay-proof.txt
unset RSCTF_FLAG
exec java RelayServer
