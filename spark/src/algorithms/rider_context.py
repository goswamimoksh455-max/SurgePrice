# FILE: spark/src/algorithms/rider_context.py

def compute_battery_score(battery_pct, is_charging=False):
    if is_charging or battery_pct >= 50:
        return 0.0
    if battery_pct >= 30:
        return 0.1 * (50 - battery_pct) / 20
    if battery_pct >= 20:
        return 0.1 + 0.3 * (30 - battery_pct) / 10
    if battery_pct >= 10:
        return 0.4 + 0.3 * (20 - battery_pct) / 10
    if battery_pct >= 5:
        return 0.7 + 0.2 * (10 - battery_pct) / 5
    return 0.9 + 0.1 * (5 - battery_pct) / 5


def compute_route_premium(pickup_zone, dropoff_zone, is_airport=False, is_return=False, is_recurring=False):
    premium = 0.0
    if is_airport:
        premium += 0.15
    zone_p = {"airport": 0.12, "commercial": 0.05, "nightlife": 0.08, "residential": 0.0, "mixed": 0.02}
    premium += zone_p.get(pickup_zone, 0.0) * 0.5
    premium += zone_p.get(dropoff_zone, 0.0) * 0.5
    if is_return:
        premium -= 0.05
    if is_recurring:
        premium -= 0.03
    return max(0.0, min(0.25, premium))


def compute_history_score(rider_tier, avg_accepted_surge=1.0, cancellation_rate=0.0):
    score = {"new": 0.0, "regular": -0.02, "frequent": -0.05, "vip": -0.10}.get(rider_tier, 0.0)
    if avg_accepted_surge > 2.0:
        score += 0.05
    if cancellation_rate > 0.10:
        score += 0.05
    return max(-0.15, min(0.10, score))


def compute_context_multiplier(rider_context):
    if not rider_context:
        return 1.0

    battery = compute_battery_score(
        rider_context.get("battery_pct", 100),
        rider_context.get("is_charging", False))

    route = compute_route_premium(
        rider_context.get("pickup_zone_type", "mixed"),
        rider_context.get("dropoff_zone_type", "mixed"),
        rider_context.get("is_airport_ride", False),
        rider_context.get("is_return_trip", False),
        rider_context.get("is_recurring_route", False))

    history = compute_history_score(
        rider_context.get("rider_tier", "new"),
        rider_context.get("avg_accepted_surge", 1.0),
        rider_context.get("cancellation_rate", 0.0))

    adjustment = history + route
    urgency = 1.0 + battery * 0.05
    return round((1.0 + adjustment) * urgency, 4)
