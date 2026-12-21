---
name: pptx-design-deck
description: >-
  Use this skill when creating, editing, auditing, or visually verifying product
  design and project presentation decks (.pptx) on Windows using python-pptx,
  Pillow, and PowerPoint COM slide export.
---

# Presentation & Design Deck Workflow (`python-pptx`)

Build crisp 16:9 product design decks and verify both geometry and rendered pixels using the bundled scripts in `./scripts/`.

## 1. Windows Execution

Run all scripts with Scoop Python explicitly (never rely on `.exe` shims in `Scripts/` if blocked by Application Control Policy):

```powershell
%USERPROFILE%\scoop\apps\python\current\python.exe -X utf8 <script.py> ...
```

## 2. Layout & Content Standards

- **Slide dimensions**: 16:9 widescreen (`13.333 x 7.5 in`) with `>= 0.4 in` outer margins on text boxes (`0.25 in` triggers `TIGHT_MARGIN` in audit).
- **Zero decorative noise**: Omit redundant horizontal/vertical divider lines (`謎の分ける線`) and avoid tautological labels (e.g., use `ペルソナ` directly rather than `対象ユーザー：ペルソナ`).
- **Preserve image aspect ratio**: Inspect `PIL.Image.open(path).size` before `slide.shapes.add_picture()`, and pass **only** `width=...` OR `height=...` (never mismatched both, which `audit_pptx.py` flags when >3% distorted).
- **Minimum font sizes**: Keep body/caption text `>= 10–12 pt` (`SMALL_FONT` warns below `10 pt`), headings `16–18 pt`, slide titles `26–32 pt`, using consistent Japanese/Latin sans-serif fonts (`Yu Gothic UI` / `Meiryo UI`).

## 3. Mandatory Build → Audit → Render → Inspect Loop

After creating or updating a `.pptx` file, run **both** verification scripts before finishing:

1. **Structural & Bounds Audit** ([audit_pptx.py](./scripts/audit_pptx.py)):
   Checks `OUT_OF_BOUNDS`, `TIGHT_MARGIN`, `TEXT_OVERLAP`, `ASPECT_DISTORTION` (>3%), `SMALL_FONT` (<10pt), and font inventory:
   ```powershell
   %USERPROFILE%\scoop\apps\python\current\python.exe -X utf8 "%USERPROFILE%\.gemini\config\skills\pptx-design-deck\scripts\audit_pptx.py" "<deck.pptx>" --strict
   ```
2. **PNG Export via PowerPoint COM** ([export_slides_png.py](./scripts/export_slides_png.py)):
   Opens `<deck.pptx>` read-only without closing any already-open user PowerPoint session, exports `slide_01.png`..`slide_NN.png` cleanly even with Japanese file paths:
   ```powershell
   %USERPROFILE%\scoop\apps\python\current\python.exe -X utf8 "%USERPROFILE%\.gemini\config\skills\pptx-design-deck\scripts\export_slides_png.py" "<deck.pptx>" "<out_dir>" --width 1920
   ```
3. **Visual Inspection**: Read the exported slide PNGs via `read_file` to catch awkward Japanese line wraps, clipped bullets, or low text contrast, then rebuild and re-verify if needed.
