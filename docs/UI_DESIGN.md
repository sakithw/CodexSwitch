# CodexSwitch dashboard

## Working with profiles

The first run offers profile creation or an explicit legacy import. After that, **New profile** opens a separate editor. The editor supports a name, description, eight color choices, favorite status, an optional default folder and an initials preview. Closing the editor discards unsaved input. The engine preserves other metadata on edit. Duplicating preferences creates a new native profile with a fresh ID and empty history.

Search filters the in-memory snapshot by name, description or GitHub preference. Favorites sort first, followed by name. The count reflects visible matches. A card shows initials, its local name, legacy status, current project and last opening time. The timestamp updates when painted. There is no refresh timer.

Choose **Open VS Code** on a configured card or **Select folder** on one without a project. **Change project** shows the path in an editable field, the existing default and recent folders. Use **Use project** to accept the choice. A folder dropped on a card goes through this same panel. Dropping a folder does not launch the editor.

The three-dot menu collects launch, recent folders, project changes, editing, duplication, favorite and removal actions. Removing a profile leaves projects and host state intact. Settings includes appearance, keep-open behavior, dependency actions and legacy import. A file presence indicator cannot verify sign-in.

## Project navigation

**Recent** and **Projects** open the [project library](PROJECT_MANAGEMENT.md) from the profile dashboard. The library reuses native search fields, themes and action buttons with compact rows. Use `./scripts/capture.ps1 -Projects` to capture the Phase 6 screens into `dist/screenshots/phase6`.

## Layout and rendering

The native window uses a 900 × 650 logical client area initially and retains Windows resizing, snap, minimize and maximize. The header and footer stay in place. The card viewport starts at 182 logical pixels. Wide rows use a 102-pixel pitch. Below 710 pixels, the 116-pixel rows place project actions below the name. The minimum outer window is 580 × 575 logical pixels. Larger collections use the mouse wheel, position strip, arrows or page keys.

Each visible row has four reusable native button controls. Offscreen profiles have no dedicated window. A larger window grows the control pool and a smaller window hides unused slots. The same layout functions create control geometry and paint the surrounding GDI content. The UI thread owns controls, fonts, brushes and the profile snapshot. Drawing restores prior DC selections. The application releases cached drawing objects at DPI changes and teardown. Hover invalidates individual controls. Layout changes also refresh the parent canvas. Storage, scanning and launch work use the existing single-operation worker and posted completion message.

## Design tokens

| Role | Dark | Light |
| --- | --- | --- |
| Canvas | #101114 | #F5F6F8 |
| Surface and hover | #1A1C21 / #23262D | #FFFFFF / #F0F1F5 |
| Border | #2C3038 | #DDE1E7 |
| Primary and hover | #5456DF / #6264ED | #4F46E5 / #4338CA |
| Text and secondary | #F4F4F5 / #A1A1AA | #18181B / #52525B |
| Focus | #A5B4FC | #4338CA |
| Success, warning, danger | #22C55E / #F59E0B / #FF7777 | #15803D / #A16207 / #B91C1C |

System appearance is the default. Windows high contrast overrides custom palettes with system colors. The app listens for settings and theme changes. The design uses Segoe UI, Segoe UI Variable Text for larger headings where installed, Segoe MDL2 Assets for symbols and Windows font fallback for scripts such as Sinhala. Card radius is 10 logical pixels. Standard button height is 36, the header mark is 32 and outer margins are 28 or 16 on narrow displays. Dimensions scale from 96 DPI.

## Keyboard and accessibility

| Key | Action |
| --- | --- |
| Ctrl+N | New profile |
| Ctrl+F | Focus dashboard search |
| Ctrl+, | Open Settings |
| Tab / Shift+Tab | Move through visible enabled controls |
| Up / Down | Navigate profiles outside text fields |
| Page Up / Page Down / Home / End | Move by page or to an endpoint |
| Enter | Activate the focused action or launch the selected profile outside typing contexts |
| F2 | Edit the focused profile |
| F5 | Refresh dependencies from the dashboard |
| Escape | Close the panel, clear search or return focus to search |

Native buttons carry text names even when the visual is an icon. Selection uses outlines, checkmarks and status words. Long labels use ellipses. The project panel supports selecting and copying the full path. Owner-drawn content, keyboard order, high contrast, complex scripts and multiple monitors require additional assistive technology and display testing.

## Icon and verification

The Go generator in `scripts/icon` rasterizes two opposing arrows over an indigo-violet tile. PNG-compressed ICO entries are 16, 20, 24, 32, 40, 48, 64, 128 and 256 pixels. The build scripts run the generator and GNU windres to produce a Windows AMD64 resource object. The application uses the embedded icon for its window class and header.

Run `./scripts/capture.ps1` after a release build to collect window-only screenshots in `dist/screenshots/phase4`. The script uses disposable copies with fictional data under .cache. Run `./scripts/capture.ps1 -Stress` in a fresh PowerShell session for repeated theme, editor and size changes. The high-DPI capture reflects the actual host scale. The harness never changes Windows display settings.

## Phase 8 verification

The shortcut table lists defaults. See [Settings](SETTINGS.md) for remapping, compact cards and tray behavior. Run `./scripts/capture.ps1 -Settings` to capture the settings and tray views in dist/screenshots/phase8 and test cooperative exit. Use a fresh PowerShell process for each capture run.
