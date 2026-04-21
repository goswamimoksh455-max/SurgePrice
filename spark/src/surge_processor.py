# FILE: spark/src/surge_processor.py
import math
import time

from pyspark.sql import SparkSession
from pyspark.sql import functions as F
from pyspark.sql.types import FloatType

from schemas.event_schemas import RIDE_REQUEST_SCHEMA, DRIVER_LOCATION_SCHEMA
from algorithms.surge_calculator import compute_base_surge
from algorithms.smoothing import apply_temporal_smoothing, quantize_surge


def create_spark_session():
    return (SparkSession.builder
        .appName("AtlasRide-SurgeProcessor")
        .master("spark://spark-master:7077")
        .config("spark.sql.shuffle.partitions", "12")
        .config("spark.jars.packages", "org.apache.spark:spark-sql-kafka-0-10_2.12:3.5.0")
        .config("spark.sql.adaptive.enabled", "true")
        .getOrCreate())


_redis_pool = None

def get_redis_pool():
    global _redis_pool
    if _redis_pool is None:
        import redis
        _redis_pool = redis.ConnectionPool(host='redis', port=6379, db=0, max_connections=20, socket_timeout=5)
    return _redis_pool


def write_demand_to_redis(batch_df, batch_id):
    if batch_df.isEmpty():
        return
    import redis as r
    conn = r.Redis(connection_pool=get_redis_pool())
    pipe = conn.pipeline(transaction=False)
    rows = batch_df.collect()
    for row in rows:
        pipe.hset(f"demand:{row['h3_cell_id']}", mapping={
            'count': str(row['demand_count']),
            'updated_at': str(int(time.time() * 1000))})
        pipe.expire(f"demand:{row['h3_cell_id']}", 600)
    try:
        pipe.execute()
        print(f"📊 Demand batch {batch_id}: {len(rows)} cells")
    except Exception as e:
        print(f"❌ Demand Redis error: {e}")


def write_supply_to_redis(batch_df, batch_id):
    if batch_df.isEmpty():
        return
    import redis as r
    conn = r.Redis(connection_pool=get_redis_pool())
    pipe = conn.pipeline(transaction=False)
    rows = batch_df.collect()
    for row in rows:
        pipe.hset(f"supply:{row['h3_cell_id']}", mapping={
            'count': str(row['supply_count']),
            'updated_at': str(int(time.time() * 1000))})
        pipe.expire(f"supply:{row['h3_cell_id']}", 600)
    try:
        pipe.execute()
        print(f"🚗 Supply batch {batch_id}: {len(rows)} cells")
    except Exception as e:
        print(f"❌ Supply Redis error: {e}")


def compute_surge_batch(batch_df, batch_id):
    """Compute surge multipliers for all cells with active demand.

    BUG-13 fix: uses algorithms from algorithms/ package instead of inline reimplementation.
    BUG-14 fix: this function intentionally scans Redis for demand/supply rather than using
    the batch DataFrame, since surge requires cross-stream data (demand + supply together).
    It's triggered periodically by any stream's batch to keep surge values fresh.
    """
    import redis as r
    conn = r.Redis(connection_pool=get_redis_pool())
    demand_keys = conn.keys("demand:*")
    if not demand_keys:
        return

    pipe = conn.pipeline(transaction=False)
    now_ms = int(time.time() * 1000)
    surging = []

    for key in demand_keys:
        cell_id = key.decode().replace("demand:", "")
        dd = conn.hgetall(f"demand:{cell_id}")
        if not dd:
            continue
        demand = int(dd.get(b'count', b'0'))
        updated = int(dd.get(b'updated_at', b'0'))
        if now_ms - updated > 300000:
            continue
        sd = conn.hgetall(f"supply:{cell_id}")
        supply = int(sd.get(b'count', b'0')) if sd else 0
        prev = conn.hget(f"surge:{cell_id}", "surge_multiplier")
        prev_surge = float(prev) if prev else None

        # BUG-13 fix: use algorithm module instead of inline computation
        surge = compute_base_surge(demand, supply)

        # Apply temporal smoothing from algorithms
        surge = apply_temporal_smoothing(surge, prev_surge, alpha=0.3)

        # Quantize to 0.1 steps
        surge = quantize_surge(surge)

        ratio = demand / max(supply, 1)
        pipe.hset(f"surge:{cell_id}", mapping={
            'surge_multiplier': str(round(surge, 1)),
            'demand': str(demand), 'supply': str(supply),
            'ratio': str(round(ratio, 3)),
            'updated_at': str(now_ms)})
        pipe.expire(f"surge:{cell_id}", 600)

        if surge > 1.0:
            pipe.zadd("surge:active_cells", {cell_id: surge})
            surging.append((cell_id, surge, demand, supply))
        else:
            # BUG-17 fix: remove cells from sorted set when surge decays to baseline
            pipe.zrem("surge:active_cells", cell_id)

    try:
        pipe.execute()
        if surging:
            print(f"⚡ Surge batch {batch_id}: {len(surging)} cells surging")
            for c, s, d, su in sorted(surging, key=lambda x: -x[1])[:5]:
                print(f"   🔥 {c}: {s}x (D:{d} S:{su})")
    except Exception as e:
        print(f"❌ Surge error: {e}")


def run_surge_pipeline():
    print("=" * 60)
    print("🚀 ATLASRIDE SURGE PROCESSOR — STARTING")
    print("=" * 60)

    spark = create_spark_session()
    spark.sparkContext.setLogLevel("WARN")

    # Read streams
    ride_raw = (spark.readStream.format("kafka")
        .option("kafka.bootstrap.servers", "kafka-1:9092,kafka-2:9093")
        .option("subscribe", "ride-requests")
        .option("startingOffsets", "latest")
        .option("failOnDataLoss", "false").load())

    rides = (ride_raw
        .select(F.from_json(F.col("value").cast("string"), RIDE_REQUEST_SCHEMA).alias("d"))
        .select("d.*")
        .withColumn("event_time", F.to_timestamp(F.col("timestamp") / 1000))
        .withWatermark("event_time", "2 minutes"))

    driver_raw = (spark.readStream.format("kafka")
        .option("kafka.bootstrap.servers", "kafka-1:9092,kafka-2:9093")
        .option("subscribe", "driver-locations")
        .option("startingOffsets", "latest")
        .option("failOnDataLoss", "false").load())

    drivers = (driver_raw
        .select(F.from_json(F.col("value").cast("string"), DRIVER_LOCATION_SCHEMA).alias("d"))
        .select("d.*")
        .withColumn("event_time", F.to_timestamp(F.col("timestamp") / 1000))
        .withWatermark("event_time", "1 minute"))

    # Demand — BUG-16 fix: use "update" output mode for real-time results
    demand = (rides
        .groupBy(F.window("event_time", "5 minutes", "30 seconds"), "h3_cell_id")
        .agg(F.count("*").alias("demand_count"))
        .select(F.col("window.start").alias("window_start"),
                F.col("window.end").alias("window_end"),
                "h3_cell_id", "demand_count"))

    # Supply — BUG-15 fix: retain h3_cell_id (not aliased) and window for dedup
    supply = (drivers
        .filter(F.col("status") == "available")
        .groupBy(F.window("event_time", "2 minutes", "30 seconds"), "h3_cell_id")
        .agg(F.approx_count_distinct("driver_id").alias("supply_count"))
        .select(F.col("window.start").alias("window_start"),
                F.col("window.end").alias("window_end"),
                "h3_cell_id", "supply_count"))

    # Queries — BUG-16 fix: use "update" output mode
    q1 = (demand.writeStream.foreachBatch(write_demand_to_redis)
        .outputMode("update").trigger(processingTime="30 seconds")
        .option("checkpointLocation", "/tmp/spark-data/cp/demand")
        .queryName("demand").start())

    q2 = (supply.writeStream.foreachBatch(write_supply_to_redis)
        .outputMode("update").trigger(processingTime="30 seconds")
        .option("checkpointLocation", "/tmp/spark-data/cp/supply")
        .queryName("supply").start())

    # Surge computation: triggered periodically by the rides stream.
    # compute_surge_batch scans Redis for demand/supply directly — the batch DF
    # contents don't matter, but we need a stream to trigger the foreachBatch.
    # Using "append" mode on raw rides (no aggregation needed for trigger-only logic).
    q3 = (rides.writeStream.foreachBatch(compute_surge_batch)
        .outputMode("append").trigger(processingTime="30 seconds")
        .option("checkpointLocation", "/tmp/spark-data/cp/surge")
        .queryName("surge").start())

    print("✅ All queries started")
    spark.streams.awaitAnyTermination()


if __name__ == "__main__":
    run_surge_pipeline()
