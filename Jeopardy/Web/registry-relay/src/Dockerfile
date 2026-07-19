FROM eclipse-temurin:21.0.7_6-jdk-jammy AS build

WORKDIR /src
COPY challenge/*.java ./
RUN javac *.java

FROM eclipse-temurin:21.0.7_6-jre-jammy
WORKDIR /app
COPY --from=build /src/*.class ./
COPY challenge/entrypoint.sh /entrypoint.sh
RUN useradd -r -u 10001 range \
    && chmod 0555 /entrypoint.sh

USER range
EXPOSE 1337
ENTRYPOINT ["/entrypoint.sh"]
