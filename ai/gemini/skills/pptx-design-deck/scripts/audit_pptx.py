"""Programmatic layout, aspect-ratio, overlap, and font auditor for .pptx decks.

Usage:
  ~/scoop/apps/python/current/python.exe -X utf8 audit_pptx.py <input.pptx> [--json] [--strict]
"""

import argparse
import io
import json
import os
import sys
from PIL import Image
from pptx import Presentation
from pptx.enum.shapes import MSO_SHAPE_TYPE

EMU_PER_INCH = 914400.0


def emu_to_in(emu: int) -> float:
    return emu / EMU_PER_INCH


def iter_leaf_shapes(shapes, offset_x=0, offset_y=0):
    for shape in shapes:
        left = (shape.left or 0) + offset_x
        top = (shape.top or 0) + offset_y
        if shape.shape_type == MSO_SHAPE_TYPE.GROUP:
            yield from iter_leaf_shapes(shape.shapes, left, top)
        else:
            yield shape, left, top


def overlap_area(box_a, box_b) -> float:
    x0 = max(box_a[0], box_b[0])
    y0 = max(box_a[1], box_b[1])
    x1 = min(box_a[2], box_b[2])
    y1 = min(box_a[3], box_b[3])
    if x1 <= x0 or y1 <= y0:
        return 0.0
    return (x1 - x0) * (y1 - y0)


def audit_deck(pptx_path: str) -> dict:
    prs = Presentation(pptx_path)
    slide_w = emu_to_in(prs.slide_width)
    slide_h = emu_to_in(prs.slide_height)
    slide_area = slide_w * slide_h

    slides_report = []
    all_fonts = set()
    error_count = 0
    warning_count = 0

    for slide_idx, slide in enumerate(prs.slides, start=1):
        findings = []
        text_boxes = []

        for shape, left_emu, top_emu in iter_leaf_shapes(slide.shapes):
            w_in = emu_to_in(shape.width or 0)
            h_in = emu_to_in(shape.height or 0)
            x0 = emu_to_in(left_emu)
            y0 = emu_to_in(top_emu)
            x1 = x0 + w_in
            y1 = y0 + h_in
            area = w_in * h_in
            name = getattr(shape, "name", "Shape")

            is_full_bleed = area >= 0.95 * slide_area

            # 1. Out-of-bounds check
            if not is_full_bleed and (x0 < -0.05 or y0 < -0.05 or x1 > slide_w + 0.05 or y1 > slide_h + 0.05):
                findings.append(
                    {
                        "severity": "error",
                        "code": "OUT_OF_BOUNDS",
                        "shape": name,
                        "detail": f"Box ({x0:.2f}, {y0:.2f})..({x1:.2f}, {y1:.2f}) exceeds {slide_w:.2f}x{slide_h:.2f} in",
                    }
                )
                error_count += 1

            # 2. Text checks: margin + small font + collect for overlap
            has_text = bool(shape.has_text_frame and shape.text_frame.text.strip())
            if has_text:
                if x0 < 0.25 or y0 < 0.25 or x1 > slide_w - 0.25 or y1 > slide_h - 0.25:
                    findings.append(
                        {
                            "severity": "warning",
                            "code": "TIGHT_MARGIN",
                            "shape": name,
                            "detail": f"Text box within 0.25 in of slide edge ({x0:.2f}, {y0:.2f})..({x1:.2f}, {y1:.2f})",
                        }
                    )
                    warning_count += 1

                text_boxes.append((name, (x0, y0, x1, y1), area))

                for para in shape.text_frame.paragraphs:
                    if para.font.name:
                        all_fonts.add(para.font.name)
                    for run in para.runs:
                        if not run.text.strip():
                            continue
                        if run.font.name:
                            all_fonts.add(run.font.name)
                        sz = run.font.size.pt if run.font.size is not None else (para.font.size.pt if para.font.size else None)
                        if sz is not None and sz < 10.0:
                            findings.append(
                                {
                                    "severity": "warning",
                                    "code": "SMALL_FONT",
                                    "shape": name,
                                    "detail": f"Font size {sz:.1f}pt (<10pt) on '{run.text.strip()[:30]}'",
                                }
                            )
                            warning_count += 1

            # 3. Table font collection
            if shape.has_table:
                for row in shape.table.rows:
                    for cell in row.cells:
                        for para in cell.text_frame.paragraphs:
                            if para.font.name:
                                all_fonts.add(para.font.name)
                            for run in para.runs:
                                if run.font.name:
                                    all_fonts.add(run.font.name)
                                sz = run.font.size.pt if run.font.size is not None else None
                                if sz is not None and sz < 10.0 and run.text.strip():
                                    findings.append(
                                        {
                                            "severity": "warning",
                                            "code": "SMALL_FONT",
                                            "shape": name,
                                            "detail": f"Table font {sz:.1f}pt (<10pt) on '{run.text.strip()[:25]}'",
                                        }
                                    )
                                    warning_count += 1

            # 4. Picture aspect ratio distortion check
            if shape.shape_type == MSO_SHAPE_TYPE.PICTURE and w_in > 0 and h_in > 0:
                try:
                    with Image.open(io.BytesIO(shape.image.blob)) as im:
                        nat_w, nat_h = im.size
                    if nat_w > 0 and nat_h > 0:
                        nat_ratio = nat_w / nat_h
                        box_ratio = w_in / h_in
                        distortion = abs(nat_ratio - box_ratio) / nat_ratio
                        if distortion > 0.03:
                            findings.append(
                                {
                                    "severity": "error",
                                    "code": "ASPECT_DISTORTION",
                                    "shape": name,
                                    "detail": f"Natural {nat_w}x{nat_h} ({nat_ratio:.3f}) vs placed {w_in:.2f}x{h_in:.2f} in ({box_ratio:.3f}), diff={distortion*100:.1f}%",
                                }
                            )
                            error_count += 1
                except Exception as exc:
                    findings.append(
                        {
                            "severity": "warning",
                            "code": "IMAGE_READ_ERROR",
                            "shape": name,
                            "detail": str(exc),
                        }
                    )
                    warning_count += 1

        # 5. Pairwise text-on-text overlap
        for i in range(len(text_boxes)):
            n_a, box_a, area_a = text_boxes[i]
            for j in range(i + 1, len(text_boxes)):
                n_b, box_b, area_b = text_boxes[j]
                ov = overlap_area(box_a, box_b)
                min_area = max(min(area_a, area_b), 1e-6)
                if ov > 0.08 and (ov / min_area) > 0.05:
                    findings.append(
                        {
                            "severity": "error",
                            "code": "TEXT_OVERLAP",
                            "shape": f"{n_a} <-> {n_b}",
                            "detail": f"Overlap area {ov:.2f} sq in ({ov/min_area*100:.1f}% of smaller box)",
                        }
                    )
                    error_count += 1

        slides_report.append({"slide": slide_idx, "findings": findings})

    return {
        "file": os.path.abspath(pptx_path),
        "slide_size_inches": [round(slide_w, 3), round(slide_h, 3)],
        "slide_count": len(prs.slides),
        "fonts_used": sorted(all_fonts),
        "summary": {"errors": error_count, "warnings": warning_count},
        "slides": slides_report,
    }


def main():
    parser = argparse.ArgumentParser(description="Audit .pptx deck for layout & image issues")
    parser.add_argument("input_pptx", help="Path to .pptx file")
    parser.add_argument("--json", action="store_true", help="Print JSON output")
    parser.add_argument("--strict", action="store_true", help="Exit with code 1 if errors exist")
    args = parser.parse_args()

    abs_path = os.path.abspath(args.input_pptx)
    if not os.path.isfile(abs_path):
        print(f"File not found: {abs_path}", file=sys.stderr)
        sys.exit(1)

    report = audit_deck(abs_path)
    if args.json:
        print(json.dumps(report, ensure_ascii=False, indent=2))
    else:
        s = report["summary"]
        print(
            f"Deck: {report['file']} | {report['slide_count']} slides "
            f"({report['slide_size_inches'][0]}x{report['slide_size_inches'][1]} in)"
        )
        print(f"Fonts: {', '.join(report['fonts_used']) if report['fonts_used'] else '(default theme)'}")
        print(f"Summary: {s['errors']} errors, {s['warnings']} warnings")
        for sl in report["slides"]:
            if not sl["findings"]:
                continue
            print(f"\n  Slide {sl['slide']}:")
            for f in sl["findings"]:
                print(f"    [{f['severity'].upper()}] {f['code']} ({f['shape']}): {f['detail']}")

    if args.strict and report["summary"]["errors"] > 0:
        sys.exit(1)


if __name__ == "__main__":
    main()
