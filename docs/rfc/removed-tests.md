# Tests taken off the branch until their native UI is ported

Read each at 53e31139c, port it to the 1.0 ui, and put it back.

Back: package mygo's web view, untrusted, session, drag, flyout and fit
tests and its content tests of what connects native UI to the window
(webview_test.go, drag_test.go, content_test.go, …), and ui's own
(ui/webview_test.go, ui/platform_test.go). TestWebViewRoundedScaled is
back without the scale, until transforms are ported.

## internal/e2e

Whole files: every `internal/e2e` file importing `ui` at 53e31139c, and automation_cli_test.go. From the files kept, these declarations:

- BenchmarkContentWindowOpen
- TestCloseInFrame
- TestContentWindow
- TestContentWindowAccessHidden
- TestContentWindowAccessibility
- TestContentWindowComposingBackspace
- TestContentWindowComposingKeys
- TestContentWindowComposingReturn
- TestContentWindowContextMenu
- TestContentWindowDrawnEditMenu
- TestContentWindowEditMenuEnabled
- TestContentWindowFileDrop
- TestContentWindowIgnoreInput
- TestContentWindowInputMethod
- TestContentWindowListAccessibility
- TestContentWindowListTypeToChoose
- TestContentWindowMenuButton
- TestContentWindowObserved
- TestContentWindowPopoverMenuButton
- TestContentWindowRepaintsWhatChanged
- TestContentWindowTextAreaInputMethod
- TestContentWindowTextKeys
- TestContentWindowTextSelection
- TestContentWindowTransparent
- TestContentWindowTyping
- TestContentWindowValueText
- TestContentWindowVibrancy
- TestDraggableByDragging
- TestFlyoutEscape
- TestFlyoutModalWindow
- TestFlyoutToggle
- TestGTKCSS
- TestGlass
- TestGlassWithoutTransparent
- TestHideInFrame
- TestMenuLetters
- TestNativeFlyoutClickKeepsKeyboard
- TestNativeGlassOverWebView
- TestReorderByDragging
- TestRestoreMaximizedCaptionless
- TestRoundedOpaqueWindow
- TestRoundedSystemBacking
- TestRouterSideButtons
- TestTrayFlyout
- TestUnifiedClipboardNativeRoundTrip
- TestWindowButtonsTheme
- cookieViewApp

The harness's MYGO_E2E_COOKIE_VIEW and MYGO_E2E_AUTOMATION_APP apps went with them.

## package mygo

- clipboard_test.go: TestClipboardOwnershipAndWindowClosure
- content_inspector_test.go: TestContentInspector
- content_test.go: (decl)
- content_test.go: TestContentDuplicateKeyTellsWhere
- content_test.go: TestContentFollowsPreferences
- content_test.go: TestContentMenuRightToLeft
- content_test.go: TestContentMenuRoles
- content_test.go: view
- locale_test.go: TestContentDirection
- locale_test.go: TestContentLocale
- menu_icon_svg_test.go: TestMenuIconSVGInADrawnMenu
- menu_icon_svg_test.go: TestNewMenuIconSVG
- menu_icon_test.go: TestContentMenuIcon
- nowplaying_test.go: TestNowPlayingRaise
