# FILE: Makefile
.PHONY: all infra topics sim spark api clean

infra-up:
	docker-compose up -d
	@echo "⏳ Waiting 30s for services..."
	sleep 30
	@echo "✅ Infrastructure up"

infra-down:
	docker-compose down

topics:
	bash scripts/create-topics.sh

sim-build:
	cd simulator && go build -o bin/simulator ./cmd/simulator/

sim-run:
	cd simulator && go run ./cmd/simulator/

sim-race:
	cd simulator && go run -race ./cmd/simulator/

spark-submit:
	docker exec atlas-spark-master spark-submit \
		--master spark://spark-master:7077 \
		--packages org.apache.spark:spark-sql-kafka-0-10_2.12:3.5.0 \
		/opt/spark-app/src/main.py

api-build:
	cd api && go build -o bin/api ./cmd/api/

api-run:
	cd api && go run ./cmd/api/

all: infra-up topics

clean:
	docker-compose down -v
	rm -rf simulator/bin api/bin
