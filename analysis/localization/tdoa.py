\"\"\"
TDOA localization utilities for small controlled arrays.
Metadata / timing only — no audio.

This is research code for simulation and offline analysis.
No localization accuracy or range claims are made.
\"\"\"

from __future__ import annotations
import numpy as np
from dataclasses import dataclass
from typing import Tuple, Optional


@dataclass
class TdoaResult:
    x: float
    y: float
    uncertainty_m: float
    n_nodes: int
    residual: float


def speed_of_sound(temperature_c: float = 20.0) -> float:
    \"\"\"Approximate speed of sound in air (m/s).\"\"\"
    return 331.3 + 0.606 * temperature_c


def tdoa_from_positions(
    source: np.ndarray,
    node_positions: np.ndarray,
    c: float,
    clock_jitter_s: float = 0.0,
    rng: Optional[np.random.Generator] = None,
) -> np.ndarray:
    \"\"\"
    Simulate TDOA measurements (seconds) relative to node 0.
    Optional Gaussian clock jitter for stress-testing.
    \"\"\"
    rng = rng or np.random.default_rng()
    dists = np.linalg.norm(node_positions - source[None, :], axis=1)
    arrivals = dists / c
    tdoa = arrivals - arrivals[0]
    if clock_jitter_s > 0:
        tdoa = tdoa + rng.normal(0.0, clock_jitter_s, size=tdoa.shape)
        tdoa[0] = 0.0
    return tdoa


def localize_hyperbola_ls(
    node_positions: np.ndarray,
    tdoa_s: np.ndarray,
    c: float = 343.0,
    max_iter: int = 30,
) -> TdoaResult:
    \"\"\"
    Iterative least-squares TDOA localizer (2D).
    node_positions: (N, 2), tdoa_s: (N,) relative to node 0.
    Returns position estimate and a crude residual-based uncertainty proxy.
    Uncertainty is a placeholder metric for visualization — not a calibrated error bar.
    \"\"\"
    n = node_positions.shape[0]
    if n < 3:
        raise ValueError("need at least 3 nodes")

    # Initial guess: centroid
    x = node_positions.mean(axis=0).astype(float)

    for _ in range(max_iter):
        d = np.linalg.norm(node_positions - x[None, :], axis=1)
        d = np.maximum(d, 1e-3)
        pred = (d - d[0]) / c
        residual = tdoa_s - pred

        # Jacobian
        J = np.zeros((n, 2))
        for i in range(n):
            J[i] = (x - node_positions[i]) / (d[i] * c)
            if i == 0:
                continue
            J[i] = J[i] - (x - node_positions[0]) / (d[0] * c)
        J[0] = 0.0

        # Solve least squares on nodes 1..N-1
        try:
            delta, _, _, _ = np.linalg.lstsq(J[1:], residual[1:], rcond=None)
        except np.linalg.LinAlgError:
            break
        x = x + delta
        if np.linalg.norm(delta) < 1e-4:
            break

    d = np.linalg.norm(node_positions - x[None, :], axis=1)
    pred = (d - d[0]) / c
    res = float(np.sqrt(np.mean((tdoa_s - pred) ** 2)))
    # Crude uncertainty proxy for UI (meters) — not a statistical confidence interval
    uncertainty = float(max(5.0, res * c * 3.0))

    return TdoaResult(
        x=float(x[0]),
        y=float(x[1]),
        uncertainty_m=uncertainty,
        n_nodes=n,
        residual=res,
    )


def simulate_small_array(
    n_nodes: int = 6,
    area_m: float = 400.0,
    n_events: int = 5,
    temperature_c: float = 20.0,
    jitter_s: float = 0.0005,
    seed: int = 42,
):
    \"\"\"
    Generate a small controlled array, random sources, and localization results.
    Useful for dashboard demos and algorithm testing.
    \"\"\"
    rng = np.random.default_rng(seed)
    c = speed_of_sound(temperature_c)
    nodes = rng.uniform(0, area_m, size=(n_nodes, 2))
    results = []
    for _ in range(n_events):
        src = rng.uniform(0, area_m, size=2)
        tdoa = tdoa_from_positions(src, nodes, c, clock_jitter_s=jitter_s, rng=rng)
        est = localize_hyperbola_ls(nodes, tdoa, c=c)
        results.append(
            {
                "true": src.tolist(),
                "est": [est.x, est.y],
                "uncertainty_m": est.uncertainty_m,
                "n_nodes": est.n_nodes,
                "residual": est.residual,
            }
        )
    return {"nodes": nodes.tolist(), "events": results, "c": c}


if __name__ == "__main__":
    out = simulate_small_array()
    print("nodes", len(out["nodes"]))
    for i, e in enumerate(out["events"]):
        print(f"event {i}: true={e['true']} est={e['est']} unc={e['uncertainty_m']:.1f}m")
