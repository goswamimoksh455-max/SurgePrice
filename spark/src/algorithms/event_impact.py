# FILE: spark/src/algorithms/event_impact.py
import math

def compute_event_multiplier(phase, expected_attendance, affected_radius_km, parking_available=True, transit_accessible=True):
    size_factor = 1.0 + math.log10(max(expected_attendance, 100)) * 0.5
    phase_mult = {"pre_event": 0.4, "during": 0.1, "post_event": 1.0, "ended": 0.2}.get(phase, 0.0)
    parking_f = 1.3 if not parking_available else 1.0
    transit_f = 1.2 if not transit_accessible else 1.0
    event_surge = 1.0 + (size_factor - 1.0) * phase_mult * parking_f * transit_f
    return max(1.0, min(4.0, round(event_surge, 3)))
