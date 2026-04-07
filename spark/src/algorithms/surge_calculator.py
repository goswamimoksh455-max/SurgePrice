# FILE: spark/src/algorithms/surge_calculator.py
import math

MIN_SURGE = 1.0
MAX_SURGE = 5.0


def compute_base_surge(demand, supply):
    if supply is None or supply <= 0:
        if demand is None or demand <= 0:
            return 1.0
        return min(5.0, 1.0 + demand * 0.5)

    ratio = demand / max(supply, 1)
    if ratio <= 0.8:
        return 1.0
    elif ratio <= 1.5:
        return 1.0 + (ratio - 0.8) * 0.43
    elif ratio <= 3.0:
        return 1.3 + (ratio - 1.5) * 0.8
    else:
        return min(5.0, 2.5 + math.log2(max(ratio - 2.0, 1.0)) * 1.2)
