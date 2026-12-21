---
name: inventor-cad-modeling
description: >-
  Use this skill when designing parametric 3D CAD parts, sheet metal enclosures,
  standard DIN/ISO fasteners or flanges, verifying topology/parameters, or exporting
  STEP/STL models in Autodesk Inventor 2026 via the # inventor MCP server.
---

# Autodesk Inventor 2026 CAD Modeling (`# inventor` MCP)

Local MCP server source: `~/Documents/antigravity/wonderful-volta` (`src/server.py`, `src/inventor_api.py`).

## 1. Environment Check & Connection

- Before diagnosing COM issues or missing connections, run [check_inventor_env.py](./scripts/check_inventor_env.py):
  ```powershell
  %USERPROFILE%\scoop\apps\python\current\python.exe -X utf8 "%USERPROFILE%\.gemini\config\skills\inventor-cad-modeling\scripts\check_inventor_env.py"
  ```
- In MCP workflows, start with `status()`, call `connect(visible=True)` if not connected, and check part state cleanly with `inspect()`.
- Group risky multi-step edits with `transaction(action="begin"|"commit"|"abort")`.
- If you edit `src/inventor_api.py` on disk, call `reload_api()` (only new wrapper tool schemas require an MCP server restart; wrapper methods hot-reload via `execute_python`).

## 2. Six Failure-Prevention Rules

1. **`mm` in MCP tools vs `cm` in `execute_python` COM calls**:
   All `# inventor` tool arguments (`extrude`, `fillet`, `chamfer`, `create_sketch` `offset`, `find_face`, `find_edge`, `draw_*`, `hole*`) take **millimeters (`mm`)**. Raw Inventor COM objects exposed in `execute_python` (`app`, `doc`, `comp`, `body`, `tg`) use **centimeters (`cm`)**—divide `mm` by `10`.
2. **Always extrude base bodies `direction="positive"`**:
   `hole()` drills in `kNegativeExtentDirection`; negative-extruded bodies can cause through-all holes to silently remove zero volume. Always verify material removal with `inspect()`.
3. **`draw_polygon(radius=R, sides=6)` takes circumradius, not apothem**:
   For a hex with across-flats width `s`, pass `radius = s / math.sqrt(3)` (e.g., M16 `s=24` -> `R=13.856`).
4. **Work-plane mapping & `revolve`**:
   - `XY`: sketch `X -> +X`, `Y -> +Y`, positive `offset -> +Z`
   - `XZ`: sketch `X -> -X (mirrored!)`, `Y -> +Z`, positive `offset -> +Y`
   - `YZ`: sketch `X -> +Y`, `Y -> +Z`, positive `offset -> +X`
   - Face sketches (`create_sketch(face_index=N)`) originate at a face corner—verify 2D-to-3D mapping via `sketch.SketchToModelSpace(tg.CreatePoint2d(x_cm, y_cm))`.
   - Use `revolve(axis="Y"|"Z")` directly rather than drawing construction axis lines.
5. **Single-call finishes & fresh topology lookups**:
   - `face_index` is a 1-based integer; `edge_indices` is a comma-separated 1-based string (`"1,2,3"`).
   - **Never cache indices across features**: every extrude, flange, fillet, or chamfer renumbers faces/edges, and fillets shift adjacent edge midpoints. Always re-scan with `find_face`/`list_faces` and `find_edge`/`list_edges`.
   - Apply `chamfer` / `fillet` across all target edges in **one call** whenever possible, and leave cosmetic fillets for the end.
6. **Sheet Metal conventions**:
   - Start with `create_part(template="sheet_metal")` -> `set_sheet_metal_thickness(thickness=...)` -> `sheet_metal_face()` -> `flange(edge_indices=..., distance=..., angle=...)`.
   - Put **all cutouts for one panel into ONE sketch** directly on that panel's outer face (`find_face` -> `create_sketch(face_index=N)`), then cut with `sheet_metal_cut()` (keeps depth parametrically bound to `Thickness`, unlike `extrude` cut). Verify by checking Flat Pattern creation.

## 3. Standard Parts & Advanced COM References

- For DIN/ISO nuts, bolts, washers, and flanges (verified tables + conical revolve-cut chamfer templates), read [din-iso-templates.md](./references/din-iso-templates.md).
- For raw Inventor 2026 COM enum IDs, `TapInfo`, `HoleFeatures`, `ChamferFeatures.AddUsingDistance`, `gen_py` cleanup, and `Save` vs `SaveAs`, read [inventor-2026-api-notes.md](./references/inventor-2026-api-notes.md).

## 4. MCP Tool Map (Quick Reference)

- **Setup & Inspection**: `connect`, `status`, `create_part`, `inspect`, `list_features`, `list_faces`, `list_edges`, `find_face`, `find_edge`, `transaction`, `reload_api`
- **Parameters**: `get_parameters`, `add_parameter`, `set_parameter`
- **Sketching**: `create_sketch`, `draw_rectangle`, `draw_circle`, `draw_line`, `draw_polygon`, `draw_closed_profile`
- **Features**: `extrude`, `revolve`, `hole`, `hole_linear`, `circular_pattern`, `fillet`, `chamfer`, `delete_feature`, `suppress_feature`
- **Sheet Metal**: `set_sheet_metal_thickness`, `sheet_metal_face`, `flange`, `sheet_metal_cut`
- **Escape hatch & Export**: `execute_python`, `save_document` (empty `path` = in-place Save), `export_document` (`STEP`, etc.)
