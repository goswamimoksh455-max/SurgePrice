# FILE: Makefile
.PHONY: infra-up infra-down topics sim-build sim-run api-build api-run spark-submit ui-dev clean

# ─── Infrastructure ───
infra-up:
	docker compose up -d zookeeper kafka-1 kafka-2 redis spark-master spark-worker prometheus grafana kafka-ui
	@echo "✅ Infrastructure running"

infra-down:
	docker compose down -v
	@echo "🔻 Infrastructure stopped"

topics:
	cd scripts && create-topics.bat

# ─── Simulator ───
sim-build:
	cd simulator && go build -o ../bin/simulator ./cmd/simulator/

sim-run: sim-build
	./bin/simulator

# ─── API Server ───
api-build:
	cd api && go build -o ../bin/api ./cmd/api/

api-run: api-build
	./bin/api

# ─── Spark ───
spark-submit:
	docker compose exec spark-master spark-submit \
		--master spark://spark-master:7077 \
		--executor-memory 512m \
		--driver-memory 512m \
		--packages org.apache.spark:spark-sql-kafka-0-10_2.12:3.5.0 \
		/opt/spark-app/src/main.py

# ─── UI ───
ui-dev:
	cd ui && npm install && npm run dev

# ─── Go modules ───
mod-tidy:
	cd simulator && go mod tidy
	cd api && go mod tidy

# ─── Clean ───
clean:
	rm -rf bin/
	docker compose down -v