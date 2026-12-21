"""Safe PowerPoint COM slide-to-PNG exporter for Windows.

Usage:
  ~/scoop/apps/python/current/python.exe -X utf8 export_slides_png.py <input.pptx> <output_dir> [--width 1920]
"""

import argparse
import json
import os
import sys
import pythoncom
import win32com.client


def parse_args():
    parser = argparse.ArgumentParser(description="Export PowerPoint slides to PNG via Windows COM")
    parser.add_argument("input_pptx", help="Path to source .pptx file")
    parser.add_argument("output_dir", help="Directory where slide_XX.png files will be saved")
    parser.add_argument("--width", type=int, default=1920, help="Output PNG width in pixels (default: 1920)")
    return parser.parse_args()


def main():
    args = parse_args()
    abs_pptx = os.path.abspath(args.input_pptx)
    abs_out = os.path.abspath(args.output_dir)

    if not os.path.isfile(abs_pptx):
        print(json.dumps({"status": "error", "message": f"File not found: {abs_pptx}"}, ensure_ascii=False))
        sys.exit(1)

    os.makedirs(abs_out, exist_ok=True)

    pythoncom.CoInitialize()
    app = None
    pres = None
    was_running = False
    exported = []

    try:
        try:
            app = win32com.client.GetActiveObject("PowerPoint.Application")
            was_running = True
        except pythoncom.com_error:
            app = win32com.client.DispatchEx("PowerPoint.Application")
            was_running = False

        # Open read-only without Untitled copy or stealing window focus
        # Signature: Open(FileName, ReadOnly, Untitled, WithWindow)
        pres = app.Presentations.Open(abs_pptx, True, False, False)

        slide_w = float(pres.PageSetup.SlideWidth)
        slide_h = float(pres.PageSetup.SlideHeight)
        height = max(1, round(args.width * slide_h / slide_w))

        slide_count = pres.Slides.Count
        for idx in range(1, slide_count + 1):
            slide = pres.Slides.Item(idx)
            out_file = os.path.join(abs_out, f"slide_{idx:02d}.png")
            slide.Export(out_file, "PNG", int(args.width), int(height))
            if not os.path.isfile(out_file) or os.path.getsize(out_file) == 0:
                raise RuntimeError(f"Failed to export slide {idx} to {out_file}")
            exported.append(out_file)

        summary = {
            "status": "ok",
            "input": abs_pptx,
            "output_dir": abs_out,
            "slide_count": slide_count,
            "width": args.width,
            "height": height,
            "reused_running_powerpoint": was_running,
            "files": exported,
        }
        print(json.dumps(summary, ensure_ascii=False, indent=2))

    finally:
        if pres is not None:
            try:
                pres.Close()
            except Exception:
                pass
        if app is not None and not was_running:
            try:
                app.Quit()
            except Exception:
                pass
        pythoncom.CoUninitialize()


if __name__ == "__main__":
    main()
