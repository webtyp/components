# WeekGrid

A pure weekly time-band grid component: open weekdays in columns, establishment
opening hours on the vertical axis, and direct pointer gestures to create, move,
resize, or tap time bands.

## Import

`"webtyp.com/components/weekgrid"`

## Gestures (one way per action)

- **Drag on empty space** → creates a new band snapped to `StepMin` (default 30 min) and calls `OnCreate(day, startMin, endMin)`.
- **Drag top or bottom edge** → resizes `StartMin` or `EndMin` and calls `OnChange(id, day, startMin, endMin)`.
- **Drag band body** → moves day/hours and calls `OnChange(id, day, startMin, endMin)`.
- **Tap a band** → selects it and opens the contextual FloatBar (`Move`, plus `Repeat` when `OnRepeat` is set, `Edit` when `OnEdit` is set, `Delete` when `OnDelete` is set).

Overlapping bands in the same day split into side-by-side lanes (`LayoutDay`); non-overlapping sequential bands (e.g. `08:00–10:30` and `10:30–13:00`) stack vertically with full width.
