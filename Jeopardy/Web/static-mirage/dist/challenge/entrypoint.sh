#!/bin/sh
set -eu

env -u RSCTF_FLAG gosu bot chromedriver --port=9515 --allowed-ips=127.0.0.1 >/tmp/chromedriver.log 2>&1 &
sleep 1
exec gosu app gunicorn -b 0.0.0.0:1337 -w 1 --threads 8 --timeout 60 app:app
