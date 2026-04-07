# FILE: spark/src/algorithms/smoothing.py

def apply_temporal_smoothing(new_surge, previous_surge, alpha=0.3):
    if previous_surge is None or previous_surge < 1.0:
        return new_surge
    return round(alpha * new_surge + (1 - alpha) * previous_surge, 2)


def apply_spatial_smoothing(cell_surge, neighbor_values, weight=0.2):
    if not neighbor_values:
        return cell_surge
    valid = [v for v in neighbor_values if v is not None and v >= 1.0]
    if not valid:
        return cell_surge
    avg = sum(valid) / len(valid)
    return round((1 - weight) * cell_surge + weight * avg, 2)


def quantize_surge(surge, step=0.1):
    return round(round(surge / step) * step, 1)
