#!/bin/sh
set -eu

: "${RSCTF_FLAG:?RSCTF_FLAG is required}"
umask 077
mkdir -p /tmp/quarantine
printf '%s' "$RSCTF_FLAG" > /tmp/quarantine/report.txt
unset RSCTF_FLAG

exec php -S 0.0.0.0:1337 /app/index.php
