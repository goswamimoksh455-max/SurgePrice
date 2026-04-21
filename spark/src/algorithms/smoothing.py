# FILE: spark/src/algorithms/smoothing.py
"""
Surge smoothing algorithms to prevent jarring price jumps.
BUG-13 fix: this module is now imported by surge_processor.py.
"""
import math


def apply_temporal_smoothing(current_surge: float, previous_surge: float = None, alpha: float = 0.3) -> float:
    """
    Exponential moving average to smooth surge transitions.
    
    Args:
        current_surge: the newly computed surge
        previous_surge: the previous surge value (None if first computation)
        alpha: smoothing factor (0..1), higher = more responsive
    
    Returns:
        Smoothed surge value
    """
    if previous_surge is None or previous_surge < 1.0:
        return current_surge
    return alpha * current_surge + (1 - alpha) * previous_surge


def apply_spatial_smoothing(cell_surges: dict, neighbors_fn, weight: float = 0.2) -> dict:
    """
    Smooth surge across neighboring H3 cells to prevent hard boundaries.
    
    Args:
        cell_surges: dict of {cell_id: surge_value}
        neighbors_fn: callable(cell_id) -> list[cell_id]
        weight: influence of neighbors (0..1)
    
    Returns:
        Smoothed surge values
    """
    smoothed = {}
    for cell_id, surge in cell_surges.items():
        neighbor_ids = neighbors_fn(cell_id)
        neighbor_surges = [cell_surges.get(n, 1.0) for n in neighbor_ids if n in cell_surges]
        if neighbor_surges:
            avg_neighbor = sum(neighbor_surges) / len(neighbor_surges)
            smoothed[cell_id] = surge * (1 - weight) + avg_neighbor * weight
        else:
            smoothed[cell_id] = surge
    return smoothed


def quantize_surge(surge: float, step: float = 0.1) -> float:
    """Quantize surge to discrete steps (e.g., 1.0, 1.1, 1.2...)."""
    return max(1.0, min(5.0, round(surge / step) * step))


def apply_decay(surge: float, elapsed_seconds: float, half_life: float = 300.0) -> float:
    """
    Apply exponential decay to surge values when demand drops.
    
    Args:
        surge: current surge value
        elapsed_seconds: time since last demand update
        half_life: seconds for surge to halve toward baseline
    
    Returns:
        Decayed surge value, min 1.0
    """
    if surge <= 1.0 or elapsed_seconds <= 0:
        return surge
    decay = math.pow(0.5, elapsed_seconds / half_life)
    return max(1.0, 1.0 + (surge - 1.0) * decay)
