# FILE: spark/Dockerfile
FROM bitnami/spark:3.5

USER root
RUN pip install --no-cache-dir h3==3.7.6 redis==5.0.0 cassandra-driver==3.28.0
USER 1001

COPY src/ /opt/spark-app/src/
