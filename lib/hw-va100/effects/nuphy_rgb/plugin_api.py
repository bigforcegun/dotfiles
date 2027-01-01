"""Public API for plugin authors.

Import from here, not internal modules.  When writing a keyboard
effect as a plugin, everything you need is re-exported from this module::

    from nuphy_rgb.plugin_api import AudioFrame, NUM_LEDS, grid_to_leds
"""

from nuphy_rgb.audio import AudioFrame, ExpFilter, NUM_CHROMA_BINS
from nuphy_rgb.effects.grid import (
    LED_ROW_COL,
    LED_X,
    LED_XY,
    LED_Y,
    MAX_COLS,
    NEIGHBORS,
    NUM_LEDS,
    NUM_ROWS,
    RC_TO_LED,
    ROWS,
    VALID_MASK,
    X_GRID,
    Y_GRID,
    blur3,
    gradient_mag,
    grid_to_leds,
)
from nuphy_rgb.visualizer import Visualizer, freq_to_hue
from nuphy_rgb.visualizer_params import VisualizerParam

__all__ = [
    # Audio
    "AudioFrame",
    "ExpFilter",
    "NUM_CHROMA_BINS",
    # Keyboard grid
    "NUM_LEDS",
    "NUM_ROWS",
    "MAX_COLS",
    "ROWS",
    "LED_XY",
    "LED_ROW_COL",
    "LED_X",
    "LED_Y",
    "RC_TO_LED",
    "NEIGHBORS",
    "X_GRID",
    "Y_GRID",
    "VALID_MASK",
    "blur3",
    "gradient_mag",
    "grid_to_leds",
    # Protocols
    "Visualizer",
    # Utilities
    "freq_to_hue",
    # Parameters
    "VisualizerParam",
]
