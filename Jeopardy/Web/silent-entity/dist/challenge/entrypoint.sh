#!/bin/sh
set -eu

if [ -z "${RSCTF_FLAG:-}" ]; then
    echo "RSCTF_FLAG must be set to a nonempty value" >&2
    exit 1
fi

chmod 0600 /flag.b64
printf '%s' "$RSCTF_FLAG" | base64 -w0 > /flag.b64
chmod 0400 /flag.b64
unset RSCTF_FLAG

exec gunicorn -b 0.0.0.0:1337 -w 2 app:app
