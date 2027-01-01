"""Write frames of one effect to stdout, driven by a synthetic 120 BPM beat. Needs numpy.

usage: player.py EFFECT SECONDS FPS     (SECONDS 0 = endless)
"""

import importlib
import math
import os
import sys
import time
from pathlib import Path

sys.dont_write_bytecode = True
sys.path.insert(0, str(Path(__file__).resolve().parent))

from nuphy_rgb.audio import NUM_SPECTRUM_BINS, AudioFrame  # noqa: E402

CHORDS = [(9, 0, 4), (5, 9, 0), (0, 4, 7), (7, 11, 2)]
BEAT = 0.5


class SyntheticBeat:
    def __init__(self):
        self.beat = self.half = None

    def frame(self, t):
        beat, half = int(t / BEAT), int(t / BEAT * 2)
        new_beat, new_half = beat != self.beat, half != self.half
        self.beat, self.half = beat, half
        phase = (t % BEAT) / BEAT
        half_phase = (t % (BEAT / 2)) / (BEAT / 2)
        chord = CHORDS[(beat // 4) % 4]
        note = chord[half % 3]
        bass = math.exp(-4 * phase)
        highs = 0.9 * math.exp(-6 * half_phase)
        mids = 0.45 + 0.3 * math.sin(t * 1.7)
        loudness = 0.18 + 0.14 * bass

        def level(i):
            if i < NUM_SPECTRUM_BINS * 0.2:
                value = bass
            elif i < NUM_SPECTRUM_BINS * 0.65:
                value = mids * (0.5 + 0.5 * math.sin(i * 1.3 + t * 3))
            else:
                value = highs * (0.5 + 0.5 * math.sin(i * 2.1 + t * 5))
            return min(1.0, max(0.0, value))

        chroma = [0.08] * 12
        for n in chord:
            chroma[n] = 0.6
        chroma[note] = 1.0
        return AudioFrame(
            bass=bass, mids=mids, highs=highs,
            dominant_freq=70 * 2 ** (note / 12) * (1 if phase < 0.3 else 8),
            rms=loudness * 2, raw_rms=loudness, timestamp=t,
            is_beat=new_beat, mid_beat=new_beat and beat % 2 == 1, high_beat=new_half,
            onset_strength=(0.9 if beat % 4 == 0 else 0.4) if new_beat else 0.05,
            spectral_flux=bass * 0.5,
            spectrum=tuple(level(i) for i in range(NUM_SPECTRUM_BINS)),
            chroma=tuple(chroma),
            spectral_centroid=1500 + 2500 * highs, spectral_flatness=0.2,
            tonal_change=0.8 if new_beat and beat % 4 == 0 else 0.0,
            pitch_midi=60.0 + note, voiced_prob=0.9, beat_period=BEAT,
        )


def load(name):
    """The effect class of a package: the one class with a `render` method defined there."""
    module = importlib.import_module(f"nuphy_rgb.effects.{name.replace('-', '_')}.effect")
    found = [c for c in vars(module).values()
             if isinstance(c, type) and c.__module__ == module.__name__ and hasattr(c, "render")]
    if len(found) != 1:
        raise SystemExit(f"{name}: expected one effect class, found {len(found)}")
    return found[0]()


def main():
    name, seconds, fps = sys.argv[1], float(sys.argv[2]), float(sys.argv[3])
    effect, beat = load(name), SyntheticBeat()
    started, step = time.monotonic(), 0
    while not seconds or step < seconds * fps:
        pixels = effect.render(beat.frame(step / fps))
        sys.stdout.buffer.write(bytes(int(v) for rgb in pixels for v in rgb))
        sys.stdout.buffer.flush()
        step += 1
        time.sleep(max(0.0, started + step / fps - time.monotonic()))


if __name__ == "__main__":
    try:
        main()
    except (KeyboardInterrupt, BrokenPipeError):
        os._exit(0)
