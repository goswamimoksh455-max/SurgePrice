# FILE: spark/src/algorithms/weather_impact.py

def compute_weather_multiplier(severity, condition, rain_mm_h=0, wind_speed_kmh=0, visibility_km=10, temperature_c=20):
    demand_boost = {
        "clear": 0.0, "cloudy": 0.02, "light_rain": 0.30, "heavy_rain": 0.65,
        "snow": 0.80, "storm": 1.00, "fog": 0.15, "heat_wave": 0.25, "freezing": 0.40,
    }.get(condition, 0.0)

    if rain_mm_h > 0:
        demand_boost += min(rain_mm_h * 0.05, 0.4)
    if temperature_c > 35:
        demand_boost += 0.20
    elif temperature_c < -5:
        demand_boost += 0.35

    supply_penalty = {
        "clear": 0.0, "cloudy": 0.0, "light_rain": 0.10, "heavy_rain": 0.25,
        "snow": 0.35, "storm": 0.55, "fog": 0.12, "heat_wave": 0.08, "freezing": 0.20,
    }.get(condition, 0.0)

    if wind_speed_kmh > 50:
        supply_penalty += 0.15
    elif wind_speed_kmh > 30:
        supply_penalty += 0.05

    weather_surge = 1.0 + (demand_boost * 0.6 + supply_penalty * 0.4)
    return max(1.0, min(2.0, round(weather_surge, 3)))
