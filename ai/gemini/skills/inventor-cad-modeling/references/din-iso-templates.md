# DIN / ISO Standard Mechanical Parts — Parametric Reference

Use these verified standard dimensions (mm) with `# inventor` MCP tools or direct Python scripts against `~/Documents/antigravity/wonderful-volta/src/inventor_api.py`.

---

## 1. Standard Dimension Tables (mm)

### DIN 934 / ISO 4032 — Hex Nut
Helper: `circumradius = s / math.sqrt(3)`, `apothem = s / 2`.

| Thread | `s` (Across Flats) | `m` (Height) | Coarse Pitch |
|---|---|---|---|
| M5  | 8   | 4.0  | 0.8  |
| M6  | 10  | 5.0  | 1.0  |
| M8  | 13  | 6.5  | 1.25 |
| M10 | 16  | 8.0  | 1.5  |
| M12 | 18  | 10.0 | 1.75 |
| M14 | 21  | 11.0 | 2.0  |
| M16 | 24  | 13.0 | 2.0  |
| M18 | 27  | 15.0 | 2.5  |
| M20 | 30  | 16.0 | 2.5  |
| M22 | 32  | 18.0 | 2.5  |
| M24 | 36  | 19.0 | 3.0  |
| M27 | 41  | 22.0 | 3.0  |
| M30 | 46  | 24.0 | 3.5  |
| M36 | 55  | 29.0 | 4.0  |

### DIN 933 (Full Thread) / DIN 931 (Partial Thread) — Hex Bolt

| Thread | `s` (Across Flats) | `k` (Head Height) | Common Lengths |
|---|---|---|---|
| M6  | 10 | 4.0  | 8–200  |
| M8  | 13 | 5.3  | 10–300 |
| M10 | 16 | 6.4  | 16–300 |
| M12 | 18 | 7.5  | 20–300 |
| M16 | 24 | 10.0 | 25–300 |
| M20 | 30 | 12.5 | 30–300 |
| M24 | 36 | 15.0 | 40–300 |
| M30 | 46 | 18.7 | 60–300 |

### DIN 125 Type A (ISO 7089) — Flat Washer

| Thread | `d1` (Inner Bore) | `d2` (Outer Dia) | `t` (Thickness) |
|---|---|---|---|
| M5  | 5.3  | 10 | 1.0 |
| M6  | 6.4  | 12 | 1.6 |
| M8  | 8.4  | 16 | 1.6 |
| M10 | 10.5 | 20 | 2.0 |
| M12 | 13.0 | 24 | 2.5 |
| M14 | 15.0 | 28 | 2.5 |
| M16 | 17.0 | 30 | 3.0 |
| M20 | 21.0 | 37 | 3.0 |
| M24 | 25.0 | 44 | 4.0 |
| M30 | 31.0 | 56 | 4.0 |

---

## 2. Parametric Recipes

### DIN 934 Hex Nut (Conical Revolve-Cut Chamfer)
Do **not** use `chamfer()` for DIN 934 nut chamfers (it leaves 12 flat edge facets). Use a 30° triangular profile on `XZ` revolved around `axis="Z"`, which produces the true conical chamfer (`Cone: 2` faces in `list_faces`).

```python
import math
# Example: M16 DIN 934
s, m, diameter, pitch = 24, 13.0, 16, 2.0
R = s / math.sqrt(3)
r_in, r_out = s / 2 - 1, s / 2 + 2
drop = (r_out - r_in) * math.tan(math.radians(30))

# Via MCP tool sequence or execute_python:
# 1. create_part(template="metric", name="HexNut_M16_DIN934")
# 2. create_sketch(plane="XY") -> draw_polygon(radius=R, sides=6) -> extrude(distance=m, direction="positive", operation="join")
# 3. hole(x=0, y=0, diameter=diameter, depth=0, tapped=True, pitch=pitch)
# 4. create_sketch(plane="XZ") -> draw_closed_profile([[r_in, m], [r_out, m], [r_out, m - drop]]) -> revolve(axis="Z", operation="cut")
# 5. create_sketch(plane="XZ") -> draw_closed_profile([[r_in, 0], [r_out, 0], [r_out, drop]]) -> revolve(axis="Z", operation="cut")
```

### DIN 933 Hex Bolt (`M16 x 50` Example)
- Keep external shank unthreaded in 3D geometry (cosmetic threads belong in 2D drawings); add a 45° 1 mm tip chamfer via `XZ` `revolve(axis="Z", operation="cut")`.
- Build head positive (`0 .. k`) on `XY`, then shaft (`negative` from `XY` down to `-length`) or stack positive from top face.

### DIN 125 Flat Washer
- Outer disc `draw_circle(diameter=d2)` -> `extrude(distance=t, direction="positive", operation="join")`
- Inner bore `draw_circle(diameter=d1)` -> `extrude(extent_type="all", operation="cut")` (no `hole()` needed).

### DIN 2573 / EN 1092 Flange (e.g., DN150 PN6)
- Outer Ø 285 mm, thickness 22 mm, center bore Ø 168 mm, bolt PCD 240 mm (`8 x M16`).
- Cut center bore + reference construction circle (`construction=True`), drill **one** bolt hole at `(PCD/2, 0)`, locate its feature index with `list_features()`, and replicate with `circular_pattern(feature_index=..., count=8, angle=360, axis="Z")`.
