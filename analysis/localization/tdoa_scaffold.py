# Backward-compatible entry point
from tdoa import simulate_small_array, localize_hyperbola_ls

if __name__ == "__main__":
    out = simulate_small_array()
    print(out["events"][0] if out["events"] else "no events")
