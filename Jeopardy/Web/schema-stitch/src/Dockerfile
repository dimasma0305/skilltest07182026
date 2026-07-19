FROM python:3.12.10-slim-bookworm
WORKDIR /app
COPY challenge/requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt
COPY challenge/app.py .
RUN useradd -r -u 10001 range
USER range
EXPOSE 1337
CMD ["gunicorn", "-b", "0.0.0.0:1337", "-w", "2", "app:app"]
