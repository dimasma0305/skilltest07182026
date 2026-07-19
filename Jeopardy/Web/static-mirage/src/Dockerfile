FROM python:3.12.10-slim-bookworm

WORKDIR /app

RUN apt-get update \
    && apt-get install -y --no-install-recommends chromium chromium-driver gosu \
    && rm -rf /var/lib/apt/lists/*

COPY challenge/requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

COPY challenge/app.py .
COPY challenge/entrypoint.sh /entrypoint.sh

RUN useradd -m -r -u 10001 app \
    && useradd -m -r -u 10002 bot \
    && chmod 0555 /entrypoint.sh

EXPOSE 1337
ENTRYPOINT ["/entrypoint.sh"]
