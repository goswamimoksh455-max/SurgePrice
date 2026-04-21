# FILE: spark/Dockerfile
FROM bitnamilegacy/spark:3.5.0

USER root

# Install Python dependencies
RUN pip install --no-cache-dir \
    h3==3.7.6 \
    redis==5.0.0 \
    cassandra-driver==3.28.0

USER 1001

# Copy application source
COPY src/ /opt/spark-app/src/

WORKDIR /opt/spark-app