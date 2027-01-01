"""Audio data the effects react to, without the capture and analysis code."""

from dataclasses import dataclass

NUM_SPECTRUM_BINS = 16
NUM_CHROMA_BINS = 12


@dataclass(frozen=True)
class AudioFrame:
    """Immutable snapshot of audio analysis for one frame."""

    bass: float
    mids: float
    highs: float
    dominant_freq: float
    rms: float
    is_beat: bool
    timestamp: float
    raw_rms: float = 0.0
    onset_strength: float = 0.0
    spectral_flux: float = 0.0
    mid_beat: bool = False
    high_beat: bool = False
    spectrum: tuple[float, ...] = (0.0,) * NUM_SPECTRUM_BINS
    chroma: tuple[float, ...] = (0.0,) * NUM_CHROMA_BINS
    spectral_centroid: float = 0.0   # Hz, like dominant_freq
    spectral_flatness: float = 0.0   # 0.0 (tonal) to 1.0 (noise)
    tonal_change: float = 0.0        # 0.0 (steady) to 1.0 (new tonal center)
    timbral_change: float = 0.0      # 0.0 (steady) to 1.0 (new arrangement)
    pitch_midi: float = 0.0          # fractional MIDI note number (0 == unvoiced)
    voiced_prob: float = 0.0         # 0.0 (unvoiced/noise) to 1.0 (confident pitch)
    beat_period: float = 0.0         # seconds between beats (0 == no stable tempo)


class ExpFilter:
    """Asymmetric exponential smoothing: fast attack, slow decay."""

    def __init__(self, alpha_rise: float = 0.8, alpha_decay: float = 0.15):
        self.alpha_rise = alpha_rise
        self.alpha_decay = alpha_decay
        self.value: float = 0.0

    def update(self, new_value: float) -> float:
        alpha = self.alpha_rise if new_value > self.value else self.alpha_decay
        self.value = alpha * new_value + (1 - alpha) * self.value
        return self.value
