# Tests taken off the branch until their native UI is ported

Read each at 53e31139c, port it to the 1.0 ui, and put it back.

Back: package mygo's web view, untrusted, session, drag, flyout and fit
tests and its content tests of what connects native UI to the window
(webview_test.go, drag_test.go, content_test.go, …), and ui's own
(ui/webview_test.go, ui/platform_test.go). TestWebViewRoundedScaled is
back without the scale, until transforms are ported.

## internal/e2e

Back, ported to the 1.0 ui: every file and declaration taken off the
branch, the harness's MYGO_E2E_COOKIE_VIEW and MYGO_E2E_AUTOMATION_APP
apps, and the helpers of native UI (content_helpers_test.go:
`fill`, `setBackground`, `clearBackground`, `countFrames`, `webViewSlot`,
`keyShortcuts`, `onMain`; access_grid_test.go: the spreadsheet of the
grid tests). A view runs once: a test waits for a frame with a Draw
counting the frames that paint its element (`countFrames`), or repaints
an element (`Element.Repaint` in `Window.Update`), since a window paints
only what changed and `Invalidate` alone draws nothing. What 1.0 has no
setter for, the accessibility tests tell through `Element.Access`: rows'
and columns' counts, places and spans, levels, role descriptions,
popups, sorting, busy, orientation, key shortcuts, autocomplete.

They compile and vet on darwin, linux and windows; none of them was run
in a desktop session yet.

Skipped, with what they need:

- TestContentWindowTextSelection: a selection shared by the texts of a
  container (`Selectable` selects within one text).
- TestContentWindowEditMenuEnabled (after the items the app enables) and
  TestContentWindowDrawnEditMenu: the Edit menu's commands in `TextInput`
  and `TextArea` (`SurfaceCommand` reaches `TextClient`s alone), and text
  inputs' own context menus.
- TestContentWindowAccessibility (after pressing) and
  TestContentWindowObserved (after the resize): assistive technology's
  actions beyond press and focus (setting a value, inserting text,
  incrementing).
- TestContentWindowIgnoreInput: `Element.IgnoreInput`.
- TestContentWindowAccessHidden: `Element.AccessHidden`.
- TestContentWindowComposingBackspace, TestContentWindowTextKeys:
  `OnTextKey`, keys of a text input heard or taken before it edits.
  (TestContentWindowComposingReturn is back with a `TextInput`'s
  `OnSubmit` in place of a text area's `OnTextKey`.)
- TestContentWindowVibrancy: `Context.Vibrancy`.
- TestReorderByDragging: lists reordering by dragging.
- TestDraggableByDragging: `Draggable`.
- TestWindowHiddenBuildsAsItHides: `Context.WindowHidden`. TestWindowActive
  is back without native UI drawn active or not (`Context.WindowActive`).
- TestTextLanguage (the overrides): an element's `Lang`.
- TestContentWindowInspector: the inspector of native UI.
- TestContentWindowTextBufferInputMethod: `ui.TextBuffer` and
  `TextAreaBuffer`.
- TestContentWindowPerspective: 3D turns of elements (`RotateY`,
  `Perspective`, `BackfaceHidden`).
- TestContentWindowTransitionBlur: `Blur` in an `Enter` style.
- TestContentWindowWebViewRoundedScaled (the scaled half): web views in a
  scaled panel.
- TestAccessDisabled (darwin, linux): `AccessDisabled`.
- TestAccessListBox: `SelectBase` and the list box roles.
- TestAccessDescribedByErrorMessageSearch,
  TestAccessDescribedByErrorOrientationSearch (after the search field,
  orientation, deletion and insertion): `DescribedBy`, `Invalid`,
  `ErrorMessage`, an element naming others to assistive technology.
- TestAccessPasswordWrite: password fields.
- TestAutomationCLI: a button's children presentational to assistive
  technology; 1.0's buttons show their label as a text inside them too,
  which numbers the snapshot's refs otherwise.

Left out of tests that are back: Combobox telling what its suggestions
complete (TestAccessAutoComplete's City), a List shown as a grid
(TestAccessGrid on Linux), an element naming the region it controls
(TestAccessControlsPopupSortSelected's Controls), keys of elements outside
collections (TestAutomation and TestAutomationOutOfSight press by ID; a
`For`'s keys sit on a group the access tree leaves out), and an element's
own Cmd+C enabling Copy on macOS (TestContentWindowEditMenuEnabled). Rows
of grids are named by their app (`Label`), as 1.0 names no element by its
content.

## package mygo

Back: TestClipboardOwnershipAndWindowClosure, TestNewMenuIconSVG (with
`ui.SVG.Image` back), TestNowPlayingRaise, TestContentLocale (without the
region), TestContentFollowsPreferences (less motion alone),
TestContentMenuRoles (the page roles alone).

Skipped, with what they need:

- TestContentInspector: the inspector of native UI.
- TestContentFollowsPreferences (the rest): `Context.Preferences` (the
  accent, the scale of text, the pointer and hover).
- TestContentMenuRoles (the edit roles): the Edit menu's commands in
  `TextInput`.
- TestContentDuplicateKeyTellsWhere: keys of elements (`Context.Key`).
- TestContentMenuRightToLeft, TestContentDirection: right to left layout.
- TestContentLocale (the region): `Context.Region`.
- TestContentMenuIcon, TestMenuIconSVGInADrawnMenu: menu items' `Icon`
  and `IconColor`.
