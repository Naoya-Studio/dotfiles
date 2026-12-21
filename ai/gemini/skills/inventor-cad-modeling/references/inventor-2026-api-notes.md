# Autodesk Inventor 2026 COM API — Field Notes

Verified behavior when driving Autodesk Inventor 2026 via `execute_python` (persistent `inv`, `app`, `doc`, `comp`, `body`, `tg`) or `~/Documents/antigravity/wonderful-volta/src/inventor_api.py`.

## 1. Units & Enum Constants (Inventor 2026)

- **Internal COM API units are centimeters (`cm`)**: always divide millimeters by `10` when calling raw Inventor COM methods. (The `# inventor` MCP tool arguments take **millimeters (`mm`)** and divide by 10 inside `inventor_api.py`.)
- **DocumentTypeEnum**: `kPartDocumentObject = 12290`
- **PartFeatureExtentDirectionEnum**:
  - `kPositiveExtentDirection = 20993`
  - `kNegativeExtentDirection = 20994`
  - `kSymmetricExtentDirection = 20995`
- **PartFeatureOperationEnum**:
  - `kJoinOperation = 20481`
  - `kCutOperation = 20482`
  - `kIntersectOperation = 20483`
  - `kSurfaceOperation = 20484`
  - `kNewBodyOperation = 20485`
- **DimensionOrientationEnum** (actual Inventor 2026 values):
  - `kHorizontalDim = 19201`
  - `kVerticalDim = 19202`
  - `kAlignedDim = 19203`
- **SurfaceTypeEnum (`Face.SurfaceType`)**:
  - `5890`: Plane, `5891`: Cylinder, `5892`/`5893`: Cone, `5894`: Sphere, `5895`: Torus

## 2. `gencache` & `GetActiveObject` Trap

Running `win32com.client.gencache.EnsureDispatch("Inventor.Application")` generates a typed cache under `%LOCALAPPDATA%\Temp\gen_py`, which breaks subsequent dynamic `GetActiveObject("Inventor.Application")` calls with `KeyError: '_dispobj_'`.

- If you ever probe typed signatures with `EnsureDispatch` in an isolated script, delete `%LOCALAPPDATA%\Temp\gen_py` immediately afterward.
- Run `./scripts/check_inventor_env.py` to detect leftover `gen_py` caches.

## 3. Inventor 2026 API Changes & Pitfalls

### Chamfer
- `CreateChamferDefinition()` was removed in Inventor 2026. Use:
  ```python
  ec = app.TransientObjects.CreateEdgeCollection()  # EdgeCollection, NOT ObjectCollection
  ec.Add(body.Edges.Item(idx))
  comp.Features.ChamferFeatures.AddUsingDistance(ec, dist_cm)
  ```
- Pass ALL target edges in ONE call because edge indices renumber immediately after each feature.

### Revolve
- Full 360°: `comp.Features.RevolveFeatures.AddFull(profile, comp.WorkAxes.Item(axis_idx), operation)`
- Partial: `AddByAngle(profile, axis, angle_rad, direction, operation)`
- Use `WorkAxes.Item(1/2/3)` (`X/Y/Z`) directly (preferred over construction lines in sketches).

### HoleFeature & TapInfo
- `CreateSimpleHoleDef` does not exist in 2026. Patterns:
  - Sketch-point: `col = app.TransientObjects.CreateObjectCollection()` (of `SketchPoints`) -> `pl = hf.CreateSketchPlacementDefinition(col)` -> `hf.AddDrilledByThroughAllExtent(pl, dia_or_tap, direction)`.
  - Edge-referenced linear placement: `pl = hf.CreateLinearPlacementDefinition(face, edge1, d1_cm, edge2, d2_cm, bias_point)` (`Point3d` required to disambiguate).
  - Counterbore: `hf.AddCBoreByDistanceExtent(pl, hole_dia_cm, depth_cm, direction, cbore_dia_cm, cbore_depth_cm)`.
- A hole-placement sketch must contain ONLY `SketchPoints.Add()`—adding construction lines breaks `AddDrilledByThroughAllExtent` (`E_FAIL`).
- `TapInfo`:
  ```python
  tap = hf.CreateTapInfo(True, "ISO Metric profile", "M16x2", "6H", True)
  ```
  ThreadType must match `C:\Users\Public\Documents\Autodesk\Inventor 2026\Design Data\XLS\en-US\thread.xlsx` (`"ISO Metric profile"`). Integer pitches omit `.0` (`"M16x2"`, not `"M16x2.0"`).

### Sheet Metal
- Thickness style (note locale decimals if applicable): `set_sheet_metal_thickness(thickness=0.8)`.
- `CreateFlangeDefinition(edges, angle_RAD, dist)` requires **radians** and silently ignores `dist`; height is set via `feat.Definition.HeightExtent.Distance.Expression = "450 mm"`, then `doc.Update()`. The MCP `flange()` tool handles this conversion automatically.
- `HeightDatumType = 75521` ("From Outer Intersection"): flange height includes material thickness.
- Cuts must be created with `sheet_metal_cut()` on a sketch placed directly on a panel face (`create_sketch(face_index=N)`), NOT `extrude(..., operation="cut")`, so depth stays bound to `Thickness`. Verify true sheet-metal topology by confirming Flat Pattern creation succeeds.

### Sketch Dimensions & Axes Mapping
- `DimensionConstraints.AddTwoPointDistance(p1, p2, orientation, textPt)` requires line endpoints or projected points (`AddByProjectingEntity(comp.WorkPoints.Item(1))`); standalone `SketchPoints.Add()` raises `E_UNEXPECTED`.
- Axis mapping:
  - `XY` (`WorkPlanes.Item(3)`, normal `+Z`): sketch `X -> +X`, `Y -> +Y`
  - `XZ` (`WorkPlanes.Item(2)`, normal `+Y`): sketch `X -> -X (mirrored!)`, `Y -> +Z`
  - `YZ` (`WorkPlanes.Item(1)`, normal `+X`): sketch `X -> +Y`, `Y -> +Z`
- Face sketches use a corner origin and arbitrary orientation; verify with `sketch.SketchToModelSpace(tg.CreatePoint2d(x_cm, y_cm))`.

### SaveAs vs Save
- `doc.SaveAs(path)` raises `E_INVALIDARG` if the file is already open under that name—call `save_document()` with an empty path (`doc.Save()`) for re-saves, or use a new filename (`_v2.ipt`).

## 4. Sketch, Mirror, Sweep, Transaction & Japanese Locale Pitfalls

- **Always unwrap COM objects cleanly**: When `gen_py` partial caches trigger missing-attribute errors (`Document`, `SketchEntity`, `PartFeature`, `ApplicationAddIn`), wrap objects with `win32com.client.dynamic.Dispatch(o._oleobj_)` (including `inv._app`).
- **`SketchArcs.AddByCenterStartEndPoint(..., CounterClockwise=False)` reverses points**: Passing `CounterClockwise=False` swaps `StartSketchPoint` and `EndSketchPoint` internally. Always pass `CounterClockwise=True` with points ordered CCW so downstream tangent chains connect to the expected endpoints.
- **Circles & explicit dimension expressions**:
  - `SketchCircles.AddByCenterRadius` does NOT auto-constrain its center to a projected point—explicitly call `AddCoincident(c.CenterSketchPoint, proj_pt)` or `AddConcentric(c, proj_edge)`.
  - `DimensionConstraints.AddRadius(arc, text_pt)` retains the arc's creation floating-point radius unless `.Parameter.Expression = "90 mm"` is explicitly set.
- **Sketch constraints & health**:
  - `GeometricConstraints` provides `AddEqualRadius` and `AddEqualLength` (there is no `AddEqual`).
  - Projected `SketchPoint` entities (e.g., `Center Point`) cannot set `.Construction = True` (raises `E_INVALIDARG`).
  - Call `sk.Solve()` before reading `sk.ConstraintStatus` (`51713 = FullyConstrained`); delete orphan non-reference `SketchPoint`s (`AttachedEntities.Count == 0`) after clearing curves during in-place edits so `51716` does not persist.
- **Mirror compute mode for trimmed sweeps**: `MirrorFeatures.CreateDefinition(oc, plane)` defaults to `47363` (`kIdenticalCompute`), which raises `E_FAIL` on trimmed sweeps against tapered/curved faces. Retry with `47362` (`kOptimizedCompute`) or `47361` (`kAdjustToModelCompute`).
- **Prevent skipped feature/workplane numbers**: Wrap trial direction, taper-sign, or mirror checks in `app.TransactionManager.StartTransaction(doc, ...)` and call `tx.Abort()` on failed attempts instead of `.Delete()` so Inventor's sequential numbering stays intact.
- **Japanese Inventor Translator CLSIDs**: `inv.export_document()` may fail looking up English translator names; invoke `dyn(app.ApplicationAddIns.ItemById(clsid)).SaveCopyAs(doc, ctx, opts, dm)` directly with STEP `{90AF7F40-0C01-11D5-8E83-0010B541CD80}` and STL `{533E9A98-FC3B-11D4-8E7E-0010B541CD80}`.
- **Japanese Appearance names for glass**: In Appearance libraries (`Inventor Material Library` / `Autodesk Appearance Library`), transparent glass entries are named `クリア`, `クリア - ライト`, `くもり - 透明`, `半透明 - 白` (not `ガラス`, which is a part-wide Material).
