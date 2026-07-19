FROM eclipse-temurin:21.0.7_6-jdk-jammy

RUN apt-get update \
    && apt-get install -y --no-install-recommends php-cli \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY challenge/ArchiveJob.java challenge/Worker.java ./
RUN javac ArchiveJob.java Worker.java

COPY challenge/index.php ./
COPY challenge/entrypoint.sh /entrypoint.sh

RUN useradd -r -u 10001 range \
    && chown -R range:range /app \
    && chmod 0555 /entrypoint.sh

USER range
EXPOSE 1337
ENTRYPOINT ["/entrypoint.sh"]
