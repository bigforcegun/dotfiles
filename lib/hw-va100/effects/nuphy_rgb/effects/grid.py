"""Spatial mapping for the Varmilo VA100 LED grid, built from leds.json."""

import json
from pathlib import Path

import numpy as np

_KEYS = json.loads((Path(__file__).resolve().parents[3] / "leds.json").read_text())

NUM_LEDS = len(_KEYS)
NUM_ROWS = 6
MAX_COLS = 21
LED_ROW_COL = [(key["row"], key["grid"]) for key in _KEYS]
LED_XY = [(key["grid_x"], key["row"] / (NUM_ROWS - 1)) for key in _KEYS]
ROWS = [
    [led for led, _ in sorted(((i, c) for i, (r, c) in enumerate(LED_ROW_COL) if r == row), key=lambda k: k[1])]
    for row in range(NUM_ROWS)
]

# (row, col) -> LED index (-1 if no key at that position)
RC_TO_LED: dict[tuple[int, int], int] = {}
for _led_idx, (_r, _c) in enumerate(LED_ROW_COL):
    RC_TO_LED[(_r, _c)] = _led_idx

# Adjacency map: (row, col) -> list of neighboring (row, col)
# Includes cardinal + diagonal neighbors that exist on the grid
NEIGHBORS: dict[tuple[int, int], list[tuple[int, int]]] = {}
for _rc in RC_TO_LED:
    _r, _c = _rc
    _nbrs = []
    for _dr, _dc in [(-1, -1), (-1, 0), (-1, 1), (0, -1), (0, 1), (1, -1), (1, 0), (1, 1)]:
        _nr, _nc = _r + _dr, _c + _dc
        if (_nr, _nc) in RC_TO_LED:
            _nbrs.append((_nr, _nc))
    NEIGHBORS[_rc] = _nbrs

# Numpy arrays for vectorized distance calculations
LED_X = np.array([xy[0] for xy in LED_XY], dtype=np.float64)
LED_Y = np.array([xy[1] for xy in LED_XY], dtype=np.float64)

# Grid-shaped arrays for effects that operate on the 2D grid
Y_GRID, X_GRID = np.mgrid[0:NUM_ROWS, 0:MAX_COLS].astype(np.float32)
VALID_MASK = np.zeros((NUM_ROWS, MAX_COLS), dtype=bool)
for _r, _c in LED_ROW_COL:
    VALID_MASK[_r, _c] = True
VALID_FLOAT = VALID_MASK.astype(np.float32)


def blur3(field: np.ndarray) -> np.ndarray:
    """3x3 box blur on a 2D array. Zero-padded edges."""
    p = np.pad(field, ((1, 1), (1, 1)), mode="constant")
    return (
        p[:-2, :-2] + p[:-2, 1:-1] + p[:-2, 2:]
        + p[1:-1, :-2] + p[1:-1, 1:-1] + p[1:-1, 2:]
        + p[2:, :-2] + p[2:, 1:-1] + p[2:, 2:]
    ) / 9.0


def gradient_mag(field: np.ndarray) -> np.ndarray:
    """Gradient magnitude via central differences. Edge-padded."""
    p = np.pad(field, ((1, 1), (1, 1)), mode="edge")
    dx = (p[1:-1, 2:] - p[1:-1, :-2]) * 0.5
    dy = (p[2:, 1:-1] - p[:-2, 1:-1]) * 0.5
    return np.sqrt(dx * dx + dy * dy)


def grid_to_leds(rgb_grid: np.ndarray) -> list[tuple[int, int, int]]:
    """Convert a (NUM_ROWS, MAX_COLS, 3) float grid [0-1] to 105 RGB tuples."""
    rgb_grid = np.clip(rgb_grid * VALID_FLOAT[..., None], 0.0, 1.0)
    out: list[tuple[int, int, int]] = [(0, 0, 0)] * NUM_LEDS
    for led in range(NUM_LEDS):
        r, c = LED_ROW_COL[led]
        out[led] = (
            int(rgb_grid[r, c, 0] * 255 + 0.5),
            int(rgb_grid[r, c, 1] * 255 + 0.5),
            int(rgb_grid[r, c, 2] * 255 + 0.5),
        )
    return out
