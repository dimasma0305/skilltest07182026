FROM python:3.12.10-slim-bookworm
WORKDIR /app
COPY challenge/requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt
COPY challenge/app.py .
COPY challenge/entrypoint.sh /entrypoint.sh
RUN useradd -r -u 10001 range \
    && install -o range -g range -m 0600 /dev/null /flag.b64 \
    && chmod 0555 /entrypoint.sh
USER range
EXPOSE 1337
ENTRYPOINT ["/entrypoint.sh"]
