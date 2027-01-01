"""Scrolling text for the Varmilo VA100: strokes one key thick, five rows high."""

FONT = """
А .###. #...# ##### #...# #...#
Б ##### #.... ####. #...# ####.
В ####. #...# ####. #...# ####.
Г ##### #.... #.... #.... #....
Д ..##. .#.#. .#.#. ##### #...#
Е #### #... ###. #... ####
Ж #.#.# #.#.# .###. #.#.# #.#.#
З ####. ....# .###. ....# ####.
И #...# #..## #.#.# ##..# #...#
Й #.#.# #..## #.#.# ##..# #...#
К #..# #.#. ##.. #.#. #..#
Л ..### .#..# .#..# .#..# #...#
М #...# ##.## #.#.# #...# #...#
Н #...# #...# ##### #...# #...#
О .###. #...# #...# #...# .###.
П ##### #...# #...# #...# #...#
Р ####. #...# ####. #.... #....
С .#### #.... #.... #.... .####
Т ##### ..#.. ..#.. ..#.. ..#..
У #...# #...# .#### ....# ####.
Ф .###. #.#.# .###. ..#.. ..#..
Х #...# .#.#. ..#.. .#.#. #...#
Ц #..#. #..#. #..#. ##### ....#
Ч #...# #...# .#### ....# ....#
Ш #.#.# #.#.# #.#.# #.#.# #####
Щ #.#.#. #.#.#. #.#.#. ###### .....#
Ъ ##... .#... .###. .#..# .###.
Ы #...# #...# ##..# #.#.# ##..#
Ь #... #... ###. #..# ###.
Э ####. ....# .#### ....# ####.
Ю #..##. #.#..# ###..# #.#..# #..##.
Я .#### #...# .#### .#..# #...#
0 .##. #..# #..# #..# .##.
1 .#. ##. .#. .#. ###
2 ###. ...# .##. #... ####
3 ###. ...# .##. ...# ###.
4 #..# #..# #### ...# ...#
5 #### #... ###. ...# ###.
6 .### #... ###. #..# .##.
7 #### ...# ..#. .#.. .#..
8 .##. #..# .##. #..# .##.
9 .##. #..# .### ...# ###.
! # # # . #
? ###. ...# .##. .... .#..
- ... ... ### ... ...
D ####. #...# #...# #...# ####.
F #### #... ###. #... #...
G .#### #.... #.### #...# .####
I ### .#. .#. .#. ###
J ..### ...#. ...#. #..#. .##..
L #... #... #... #... ####
N #...# ##..# #.#.# #..## #...#
Q .###. #...# #.#.# #..#. .##.#
R ####. #...# ####. #..#. #...#
S .#### #.... .###. ....# ####.
U #...# #...# #...# #...# .###.
V #...# #...# #...# .#.#. ..#..
W #...# #...# #.#.# ##.## #...#
Y #...# .#.#. ..#.. ..#.. ..#..
Z ##### ...#. ..#.. .#... #####
"""
GLYPHS = {line.split()[0]: line.split()[1:] for line in FONT.strip().splitlines()}
GLYPHS.update({latin: GLYPHS[cyrillic] for latin, cyrillic in zip("ABCEHKMOPTX", "АВСЕНКМОРТХ")})
GLYPHS["Ё"] = GLYPHS["Е"]
GLYPHS[" "] = ["."] * 5
LETTER_GAP = 2
KEYBOARD_WIDTH = 22.5
KEY_COVERAGE = 0.9
FULL_AT = 0.75


def unknown_letters(text):
    return sorted({ch for ch in text.upper() if ch not in GLYPHS})


def bitmap(text):
    gap = "." * LETTER_GAP
    return ["".join(GLYPHS[ch][row] + gap for ch in text.upper()) for row in range(5)]


def key_light(row_bits, left):
    """Share of a key covered by lit cells when its left edge is at `left`."""
    right = left + KEY_COVERAGE
    lit = 0.0
    for cell in range(max(0, int(left)), min(len(row_bits), int(right) + 1)):
        if row_bits[cell] == "#":
            lit += max(0.0, min(right, cell + 1) - max(left, cell))
    return min(1.0, lit / FULL_AT)


def scroll(text, leds, color, speed, fps):
    """Yield frames of the text moving from right to left, `speed` keys per second."""
    rows = bitmap(text)
    steps = int((KEYBOARD_WIDTH + len(rows[0])) / speed * fps) + 1
    for step in range(steps):
        offset = KEYBOARD_WIDTH - speed * step / fps
        frame = bytearray(len(leds) * 3)
        for key in leds:
            if key["row"] < 5:
                light = key_light(rows[key["row"]], key["x"] + 0.05 - offset)
                at = key["led"] * 3
                frame[at:at + 3] = bytes(int(light * channel) for channel in color)
        yield bytes(frame)
