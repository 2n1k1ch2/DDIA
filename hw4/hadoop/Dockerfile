FROM eclipse-temurin:8-jdk AS jdk
FROM apache/hadoop:3.4.1
USER root
COPY --from=jdk /opt/java/openjdk /opt/jdk
ENV JAVA_HOME=/opt/jdk
ENV PATH="/opt/jdk/bin:${PATH}"
