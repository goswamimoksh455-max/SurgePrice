:: FILE: scripts/create-topics.bat
@echo off
setlocal EnableDelayedExpansion

set KAFKA_CONTAINER=atlas-kafka-1
set KAFKA_BROKER=kafka-1:9092

echo ⏳ Waiting for Kafka to be ready...
set MAX_WAIT=60
set WAITED=0

:WAIT_LOOP
docker exec %KAFKA_CONTAINER% kafka-broker-api-versions --bootstrap-server %KAFKA_BROKER% >nul 2>&1
if %ERRORLEVEL% EQU 0 goto KAFKA_READY

timeout /t 2 /nobreak >nul
set /a WAITED+=2
if %WAITED% GEQ %MAX_WAIT% (
    echo ❌ Kafka not ready after %MAX_WAIT%s. Is Docker running?
    exit /b 1
)
goto WAIT_LOOP

:KAFKA_READY
echo ✅ Kafka is ready.
echo 📦 Creating Kafka topics...

:: BUG-20 fix: replication-factor 2 for fault tolerance
call :CREATE_TOPIC ride-requests 12 2
call :CREATE_TOPIC driver-locations 12 2
call :CREATE_TOPIC driver-status 6 2
call :CREATE_TOPIC ride-completions 6 2
call :CREATE_TOPIC rider-context 6 2
call :CREATE_TOPIC rider-sessions 6 2
call :CREATE_TOPIC weather-updates 3 2
call :CREATE_TOPIC weather-alerts 3 2
call :CREATE_TOPIC event-updates 3 2
call :CREATE_TOPIC surge-updates 6 2
call :CREATE_TOPIC dead-letter-queue 3 1

echo.
echo ✅ All topics created. Listing:
docker exec %KAFKA_CONTAINER% kafka-topics --list --bootstrap-server %KAFKA_BROKER%
exit /b 0

:CREATE_TOPIC
echo   Creating %1 (%2 partitions, RF=%3)...
docker exec %KAFKA_CONTAINER% kafka-topics --create --bootstrap-server %KAFKA_BROKER% --topic %1 --partitions %2 --replication-factor %3 --if-not-exists >nul 2>&1
exit /b 0