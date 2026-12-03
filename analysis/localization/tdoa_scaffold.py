\"\"\"
TDOA localization scaffold.
Accepts arrival-time differences + node positions → point estimate + uncertainty.
No audio. For offline / cluster use after authorized collection of timing data.
\"\"\"

import numpy as np

def localize_tdoa(
    node_positions: np.ndarray,
    tdoa_seconds: np.ndarray,
    speed_of_sound: float = 343.0,
):
    \"\"\"
    Extremely simplified placeholder.
    Real implementations need robust multilateration, outlier rejection,
    and proper uncertainty propagation. No accuracy claims are made here.
    \"\"\"
    if len(node_positions) < 3:
        raise ValueError("need at least 3 nodes")
    # Placeholder centroid of participating nodes
    est = node_positions.mean(axis=0)
    uncertainty_m = 50.0  # arbitrary placeholder for structure only
    return est, uncertainty_m

if __name__ == "__main__":
    nodes = np.array([[0.0, 0.0], [100.0, 0.0], [0.0, 100.0]])
    tdoa = np.array([0.0, 0.1, 0.15])
    pos, unc = localize_tdoa(nodes, tdoa)
    print("estimate", pos, "uncertainty_m", unc)
