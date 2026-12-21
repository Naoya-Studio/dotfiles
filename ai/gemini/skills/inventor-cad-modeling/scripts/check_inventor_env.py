"""Read-only Inventor MCP & COM environment diagnostic script.

Usage:
  ~/scoop/apps/python/current/python.exe -X utf8 check_inventor_env.py
"""

import json
import os
import sys
import winreg
import pythoncom
import win32com.client

REPO_ROOT = os.path.expandvars(r"%USERPROFILE%\Documents\antigravity\wonderful-volta")


def main():
    report = {
        "repo_exists": os.path.isdir(REPO_ROOT),
        "server_py": os.path.isfile(os.path.join(REPO_ROOT, "src", "server.py")),
        "inventor_api_py": os.path.isfile(os.path.join(REPO_ROOT, "src", "inventor_api.py")),
        "venv_python": os.path.isfile(os.path.join(REPO_ROOT, ".venv", "Scripts", "python.exe")),
        "gen_py_cache_dirs": [],
        "progid_registered": False,
        "inventor_running": False,
        "active_document": None,
        "warnings": [],
    }

    # Check %LOCALAPPDATA%\Temp\gen_py which breaks win32com GetActiveObject
    local_app = os.environ.get("LOCALAPPDATA", "")
    gen_py_dir = os.path.join(local_app, "Temp", "gen_py") if local_app else ""
    if gen_py_dir and os.path.isdir(gen_py_dir):
        report["gen_py_cache_dirs"].append(gen_py_dir)
        report["warnings"].append(
            f"Found gen_py cache at '{gen_py_dir}' which can cause KeyError '_dispobj_' in GetActiveObject; delete it if COM lookup fails."
        )

    pythoncom.CoInitialize()
    try:
        try:
            with winreg.OpenKey(winreg.HKEY_CLASSES_ROOT, "Inventor.Application\\CLSID") as key:
                clsid, _ = winreg.QueryValueEx(key, "")
                report["progid_registered"] = bool(clsid)
        except OSError:
            report["progid_registered"] = False
            report["warnings"].append("COM ProgID 'Inventor.Application' is not registered on this machine.")

        try:
            app = win32com.client.GetActiveObject("Inventor.Application")
            report["inventor_running"] = True
            report["open_documents"] = int(app.Documents.Count)
            active = app.ActiveDocument
            if active is not None:
                report["active_document"] = {
                    "display_name": str(active.DisplayName),
                    "full_filename": str(active.FullFileName),
                    "document_type": int(active.DocumentType),
                }
        except pythoncom.com_error:
            report["inventor_running"] = False
    except Exception as exc:
        report["warnings"].append(f"Unexpected COM probe error: {exc}")
    finally:
        pythoncom.CoUninitialize()

    print(json.dumps(report, ensure_ascii=False, indent=2))
    if not report["repo_exists"] or not report["server_py"] or not report["inventor_api_py"]:
        sys.exit(1)


if __name__ == "__main__":
    main()
