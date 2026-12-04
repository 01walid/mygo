// Package uimigrate rewrites Go code written for the immediate-mode ui of
// MyGo before 1.0 toward the retained, signal-based ui of 1.0, where the
// rewrite is mechanical and keeps what the code does: components lose
// their *ui.Context, constructors their context argument, fluent style
// methods become ui.Style literals with package style's values, the
// theme's colors become style.Palette tokens, simple
// if x.Clicked() { … } blocks become OnClick handlers, and APIs that
// moved or were renamed follow. What is not mechanical (state the view
// reads that must become signals, bound pointers, plain if and for that
// depend on state, APIs that went) gets a // TODO(mygo 1.0): comment
// saying what to do, and is listed in the result's notes.
//
// It works on syntax alone, as the old code does not build against the
// new ui: it resolves the file's import of ui and the scopes of the
// context parameters it removes, and never replaces text globally. A
// file migrated already is left as it is.
package uimigrate

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/printer"
	"go/token"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

const (
	uiPath    = "github.com/egoist/mygo/ui"
	stylePath = "github.com/egoist/mygo/style"
	// todoPrefix starts the comments the migration leaves.
	todoPrefix = "TODO(mygo 1.0): "
	sentinel   = "__mygoMigrateTODO__"
)

// Result is a file's migration.
type Result struct {
	Source  []byte
	Changed bool
	// Notes are what is left to do by hand, as "line: what", the
	// TODO comments the migration wrote (or found written already).
	Notes []string
}

// File migrates one file.
func File(filename string, source []byte) (Result, error) {
	results, err := Files(map[string][]byte{filename: source})
	return results[filename], err
}

// Files migrates files, sharing what the files of a package declare: the
// functions and methods taking a *ui.Context, whose callers drop it.
func Files(sources map[string][]byte) (map[string]Result, error) {
	fs := token.NewFileSet()
	files := map[string]*ast.File{}
	var names []string
	for name := range sources {
		names = append(names, name)
	}
	sort.Strings(names)
	takes := map[string]*packageFacts{}
	for _, name := range names {
		f, err := parser.ParseFile(fs, name, sources[name], parser.ParseComments)
		if err != nil {
			return nil, err
		}
		files[name] = f
		alias := importName(f, uiPath)
		if alias == "" {
			continue
		}
		key := filepath.Dir(name) + "\x00" + f.Name.Name
		facts := takes[key]
		if facts == nil {
			facts = &packageFacts{funcs: map[string]int{}, elements: map[string]bool{}}
			takes[key] = facts
		}
		for _, decl := range f.Decls {
			d, ok := decl.(*ast.FuncDecl)
			if !ok {
				continue
			}
			if i := contextParam(d.Type, alias); i >= 0 {
				facts.funcs[d.Name.Name] = i
			}
			if r := d.Type.Results; r != nil && len(r.List) == 1 && len(r.List[0].Names) <= 1 && isElementType(r.List[0].Type, alias) {
				facts.elements[d.Name.Name] = true
			}
		}
	}
	results := map[string]Result{}
	for _, name := range names {
		f := files[name]
		alias := importName(f, uiPath)
		if alias == "" || alias == "_" {
			results[name] = Result{Source: sources[name]}
			continue
		}
		if alias == "." {
			results[name] = Result{Source: sources[name], Notes: []string{"1: import ui with a name, not with a dot, and run migrate-ui again"}}
			continue
		}
		facts := takes[filepath.Dir(name)+"\x00"+f.Name.Name]
		m := newMigration(fs, f, alias, facts)
		m.run()
		src, notes, err := m.print()
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		results[name] = Result{Source: src, Changed: !bytes.Equal(src, sources[name]), Notes: notes}
	}
	return results, nil
}

// packageFacts are what a package's files share.
type packageFacts struct {
	// funcs are the package's functions and methods taking a
	// *ui.Context, by name, with the index of that parameter.
	funcs map[string]int
	// elements are its functions and methods returning an element of
	// ui, by name.
	elements map[string]bool
}

func importName(f *ast.File, path string) string {
	for _, im := range f.Imports {
		if p, _ := strconv.Unquote(im.Path.Value); p == path {
			if im.Name != nil {
				return im.Name.Name
			}
			return filepath.Base(path)
		}
	}
	return ""
}

// contextParam returns the index of a function type's *ui.Context
// parameter, or -1.
func contextParam(ft *ast.FuncType, alias string) int {
	if ft.Params == nil {
		return -1
	}
	i := 0
	for _, field := range ft.Params.List {
		n := max(1, len(field.Names))
		if isContextType(field.Type, alias) {
			return i
		}
		i += n
	}
	return -1
}

// isElementType reports whether e is ui.Element or *ui.…Element.
func isElementType(e ast.Expr, alias string) bool {
	if star, ok := e.(*ast.StarExpr); ok {
		e = star.X
	}
	if ix, ok := e.(*ast.IndexListExpr); ok {
		e = ix.X
	}
	sel, ok := e.(*ast.SelectorExpr)
	if !ok || !strings.HasSuffix(sel.Sel.Name, "Element") {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && id.Name == alias
}

func isContextType(e ast.Expr, alias string) bool {
	star, ok := e.(*ast.StarExpr)
	if !ok {
		return false
	}
	sel, ok := star.X.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Context" {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && id.Name == alias
}

type migration struct {
	fs    *token.FileSet
	f     *ast.File
	ui    string
	facts *packageFacts
	// style is the name the file imports package style with, chosen as
	// it is first needed.
	style     string
	styleUsed bool
	// ctx are the objects of the context parameters removed, and
	// current the functions whose bodies still use theirs, which then
	// take it with ui.Current().
	ctx     map[*ast.Object]bool
	current map[*ast.BlockStmt]string
	// migrated are the bodies of functions that took a context: the
	// view code whose plain control flow the TODOs point at.
	migrated []*ast.BlockStmt
	// todos are the comments to write before statements, declTodos
	// those to write before declarations.
	todos     map[ast.Stmt][]string
	declTodos map[ast.Decl][]string
	parents   map[ast.Node]ast.Node
	// elements are local variables holding elements made by ui's
	// constructors.
	elements map[*ast.Object]bool
	// themes are local variables holding c.Theme().
	themes map[*ast.Object]bool
	// imports used before the migration, by name.
	usedBefore map[string]int
	// made are the ui.Style literals the migration made, which the
	// styles later in a chain merge into.
	made map[*ast.CompositeLit]bool
	// noted are the states changed by handlers that a TODO named, per
	// function.
	noted map[string]bool
}

func newMigration(fs *token.FileSet, f *ast.File, alias string, facts *packageFacts) *migration {
	if facts == nil {
		facts = &packageFacts{funcs: map[string]int{}, elements: map[string]bool{}}
	}
	m := &migration{
		fs: fs, f: f, ui: alias, facts: facts,
		ctx: map[*ast.Object]bool{}, current: map[*ast.BlockStmt]string{},
		todos: map[ast.Stmt][]string{}, declTodos: map[ast.Decl][]string{}, parents: map[ast.Node]ast.Node{},
		elements: map[*ast.Object]bool{}, themes: map[*ast.Object]bool{},
		made: map[*ast.CompositeLit]bool{}, noted: map[string]bool{},
	}
	m.style = importName(f, stylePath)
	m.usedBefore = importUses(f)
	return m
}

// importUses counts the uses of each import's name in f.
func importUses(f *ast.File) map[string]int {
	uses := map[string]int{}
	ast.Inspect(f, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			if id, ok := sel.X.(*ast.Ident); ok && id.Obj == nil {
				uses[id.Name]++
			}
		}
		return true
	})
	return uses
}

func (m *migration) setParents() {
	m.parents = map[ast.Node]ast.Node{}
	var stack []ast.Node
	ast.Inspect(m.f, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if len(stack) > 0 {
			m.parents[n] = stack[len(stack)-1]
		}
		stack = append(stack, n)
		return true
	})
}

// styleName returns the name package style goes by in the file, adding
// its import when first needed: s, unless the file uses that name.
func (m *migration) styleName() string {
	m.styleUsed = true
	if m.style != "" {
		return m.style
	}
	used := map[string]bool{}
	ast.Inspect(m.f, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			used[id.Name] = true
		}
		return true
	})
	for _, name := range []string{"s", "style", "mygostyle"} {
		if !used[name] {
			m.style = name
			return name
		}
	}
	m.style = "mygostyle"
	return m.style
}

// todo leaves a TODO before the statement holding n, or before the
// declaration holding it when no statement does (a parameter's type).
func (m *migration) todo(n ast.Node, text string) {
	stmt := m.statement(n)
	if stmt == nil {
		m.declTODO(n, text)
		return
	}
	for _, t := range m.todos[stmt] {
		if strings.HasPrefix(t, text) {
			return // said already, maybe with why it is left
		}
	}
	m.todos[stmt] = append(m.todos[stmt], text)
}

// todoOnce is todo, once per text in a declaration of the top level.
func (m *migration) todoOnce(n ast.Node, text string) {
	k := strconv.Itoa(int(m.topDecl(n))) + "\x00" + text
	if m.noted[k] {
		return
	}
	m.noted[k] = true
	m.todo(n, text)
}

// declTODO leaves a TODO in the doc comment of the declaration of the
// top level holding n.
func (m *migration) declTODO(n ast.Node, text string) {
	var decl ast.Decl
	for p := n; p != nil; p = m.parents[p] {
		if d, ok := p.(ast.Decl); ok {
			if _, top := m.parents[p].(*ast.File); top {
				decl = d
			}
		}
	}
	if decl == nil {
		return
	}
	for _, t := range m.declTodos[decl] {
		if t == text {
			return
		}
	}
	m.declTodos[decl] = append(m.declTodos[decl], text)
}

// statement returns the statement in a list of statements holding n: the
// switch, not the case, for what a case clause's expressions hold.
func (m *migration) statement(n ast.Node) ast.Stmt {
	for p := n; p != nil; p = m.parents[p] {
		s, ok := p.(ast.Stmt)
		if !ok {
			continue
		}
		switch s.(type) {
		case *ast.CaseClause, *ast.CommClause:
			continue
		}
		switch m.parents[p].(type) {
		case *ast.BlockStmt, *ast.CaseClause, *ast.CommClause:
			return s
		}
	}
	return nil
}

func (m *migration) isUI(e ast.Expr, name string) bool {
	sel, ok := e.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && id.Name == m.ui && id.Obj == nil && (name == "" || sel.Sel.Name == name)
}

// isContext reports whether e is a removed context parameter.
func (m *migration) isContext(e ast.Expr) bool {
	id, ok := e.(*ast.Ident)
	return ok && id.Obj != nil && m.ctx[id.Obj]
}

func (m *migration) run() {
	m.setParents()
	// The context parameters of functions and function literals.
	ast.Inspect(m.f, func(n ast.Node) bool {
		var ft *ast.FuncType
		var body *ast.BlockStmt
		switch n := n.(type) {
		case *ast.FuncDecl:
			ft, body = n.Type, n.Body
		case *ast.FuncLit:
			ft, body = n.Type, n.Body
		default:
			return true
		}
		m.removeContextParam(ft, body)
		return true
	})
	m.setParents()
	m.findLocals()
	m.rewriteStatements()
	m.setParents()
	m.rewriteExprs()
	m.setParents()
	m.leftovers()
	m.flowTODOs()
	m.takeCurrent()
	m.fixImports()
}

// removeContextParam drops a function's *ui.Context parameter.
func (m *migration) removeContextParam(ft *ast.FuncType, body *ast.BlockStmt) {
	if ft.Params == nil {
		return
	}
	for i, field := range ft.Params.List {
		if !isContextType(field.Type, m.ui) {
			continue
		}
		name := "c"
		for _, id := range field.Names {
			if id.Obj != nil {
				m.ctx[id.Obj] = true
			}
			name = id.Name
		}
		if len(field.Names) > 1 {
			return // c, d *ui.Context: left as it is
		}
		ft.Params.List = append(ft.Params.List[:i:i], ft.Params.List[i+1:]...)
		if body != nil {
			m.migrated = append(m.migrated, body)
			if name != "_" {
				m.current[body] = name
			}
		}
		return
	}
}

// rewriteStatements rewrites the statements polling for events into
// handlers: if x.Clicked() { … } and if c.Shortcut(m, k) { … }.
func (m *migration) rewriteStatements() {
	ast.Inspect(m.f, func(n ast.Node) bool {
		var list *[]ast.Stmt
		switch n := n.(type) {
		case *ast.BlockStmt:
			list = &n.List
		case *ast.CaseClause:
			list = &n.Body
		case *ast.CommClause:
			list = &n.Body
		default:
			return true
		}
		for i, stmt := range *list {
			if s := m.pollToHandler(stmt); s != nil {
				(*list)[i] = s
			}
		}
		return true
	})
}

// polls are the old ui's methods reporting an event during a build, with
// the handler each becomes when its if holds no else.
var polls = map[string]string{
	"Clicked":         "OnClick",
	"Submitted":       "OnSubmit",
	"PressedOutside":  "OnPressOutside",
	"PressedInside":   "OnPressInside",
	"FocusLeft":       "OnFocusLeave",
	"OverlayShortcut": "OverlayShortcut",
}

// pollHints say what replaces the polls that do not become a handler by
// themselves.
var pollHints = map[string]string{
	"Clicked":             "Clicked() is gone: run the code in .OnClick(func() { … })",
	"Submitted":           "Submitted() is gone: run the code in .OnSubmit(func() { … })",
	"Changed":             "Changed() is gone: the widget writes its signal; follow it with ui.Effect, ui.Watch or a binding",
	"Hovered":             "Hovered() is gone: style the hover with Style's Hover, or follow it with .OnHover(func(in bool) { … })",
	"Pressed":             "Pressed() is gone: style the press with Style's Pressed, or use .OnPointer",
	"Focused":             "Focused() is read in a binding or with .OnFocus(func(bool) { … }); style the focus with Style's Focused",
	"DoubleClicked":       "DoubleClicked() is gone: use .OnPointer and the event's click count",
	"RightClicked":        "RightClicked() is gone: use .ContextMenu or .OnPointer",
	"LongPressed":         "LongPressed() is gone: use .OnLongPress(func() { … })",
	"RowClicked":          "RowClicked() is gone: use the collection's OnActivate or a row's OnClick",
	"Dismissed":           "Dismissed() is gone: overlays close by their open signal",
	"DroppedFiles":        "DroppedFiles() is gone: use .OnFileDrop(func(files []string) { … })",
	"FileDragOver":        "FileDragOver() is gone: use .OnFileDragOver(func(over bool) { … })",
	"Dragging":            "Dragging() is gone: use .OnDragging(func(bool) { … })",
	"DragEnded":           "DragEnded() is gone: use .OnDragging(func(bool) { … })",
	"DragMissed":          "DragMissed() is gone: use .OnDragMissed(func(at ui.Point) { … })",
	"PressedOutside":      "PressedOutside() is gone: run the code in .OnPressOutside(func() { … })",
	"PressedInside":       "PressedInside() is gone: run the code in .OnPressInside(func() { … })",
	"FocusLeft":           "FocusLeft() is gone: run the code in .OnFocusLeave(func() { … })",
	"OverlayShortcut":     "OverlayShortcut(mods, key) is gone: use .OverlayShortcut(mods, key, func() { … })",
	"WindowDoubleClicked": "WindowDoubleClicked() is gone: use .OnWindowDoubleClick(func() { … })",
}

func (m *migration) pollToHandler(stmt ast.Stmt) ast.Stmt {
	is, ok := stmt.(*ast.IfStmt)
	if !ok {
		return nil
	}
	call, ok := ast.Unparen(is.Cond).(*ast.CallExpr)
	if !ok {
		return nil
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	// The polls take no arguments but OverlayShortcut's mods and key,
	// which its handler takes before the function.
	if len(call.Args) != 0 && !m.isShortcutPoll(call) && (sel.Sel.Name != "OverlayShortcut" || len(call.Args) != 2) {
		return nil
	}
	handler := ""
	var newCall *ast.CallExpr
	body := &ast.FuncLit{Type: &ast.FuncType{Params: &ast.FieldList{}}, Body: is.Body}
	switch {
	case m.isShortcutPoll(call):
		// if c.Shortcut(mods, key) { … } → ui.Shortcut(mods, key, func() { … })
		handler = "Shortcut"
		newCall = &ast.CallExpr{
			Fun:  &ast.SelectorExpr{X: &ast.Ident{Name: m.ui, NamePos: sel.Pos()}, Sel: ast.NewIdent("Shortcut")},
			Args: append(append([]ast.Expr{}, call.Args...), body),
		}
	case polls[sel.Sel.Name] != "" && m.rootedAtUI(sel.X):
		handler = polls[sel.Sel.Name]
		newCall = &ast.CallExpr{
			Fun:  &ast.SelectorExpr{X: sel.X, Sel: &ast.Ident{Name: handler, NamePos: sel.Sel.Pos()}},
			Args: append(append([]ast.Expr{}, call.Args...), body),
		}
	default:
		return nil
	}
	if is.Init != nil || is.Else != nil || leaves(is.Body) {
		m.todo(is, pollHints[sel.Sel.Name]+" (left as it is: the if has an init, an else, or leaves the function)")
		if handler == "Shortcut" {
			m.todo(is, "c.Shortcut(mods, key) is gone: use ui.Shortcut(mods, key, func() { … })")
		}
		return nil
	}
	out := &ast.ExprStmt{X: newCall}
	m.parents[out] = m.parents[is]
	m.parents[newCall] = out
	// State the handler changes and the view reads must be signals now.
	// Once per function and state.
	var changed []string
	top := m.topDecl(is)
	for _, c := range m.assigned(is.Body) {
		key := strconv.Itoa(int(top)) + "\x00" + c
		if !m.noted[key] {
			m.noted[key] = true
			changed = append(changed, c)
		}
	}
	if len(changed) > 0 {
		m.todos[out] = append(m.todos[out], "this handler changes "+strings.Join(changed, ", ")+", which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function")
	}
	return out
}

// topDecl returns the position of the declaration at the top level
// holding n.
func (m *migration) topDecl(n ast.Node) token.Pos {
	for p := n; p != nil; p = m.parents[p] {
		if _, ok := m.parents[p].(*ast.File); ok {
			return p.Pos()
		}
	}
	return token.NoPos
}

// isShortcutPoll reports whether call is c.Shortcut(mods, key) on a
// removed context.
func (m *migration) isShortcutPoll(call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	return ok && sel.Sel.Name == "Shortcut" && m.isContext(sel.X) && len(call.Args) == 2
}

// leaves reports whether a block returns or branches out of where it is,
// which it cannot do once in a function of its own.
func leaves(b *ast.BlockStmt) bool {
	found := false
	ast.Inspect(b, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			found = true
		case *ast.BranchStmt:
			if n.Tok != token.FALLTHROUGH {
				found = true
			}
		}
		return !found
	})
	return found
}

// assigned lists what a block changes that was declared outside it.
func (m *migration) assigned(b *ast.BlockStmt) []string {
	var out []string
	seen := map[string]bool{}
	add := func(e ast.Expr) {
		root := e
		for {
			switch x := root.(type) {
			case *ast.SelectorExpr:
				root = x.X
				continue
			case *ast.IndexExpr:
				root = x.X
				continue
			case *ast.StarExpr:
				root = x.X
				continue
			case *ast.ParenExpr:
				root = x.X
				continue
			}
			break
		}
		id, ok := root.(*ast.Ident)
		if !ok || id.Name == "_" {
			return
		}
		if id.Obj != nil && id.Obj.Decl != nil {
			if d, ok := id.Obj.Decl.(ast.Node); ok && d.Pos() >= b.Pos() && d.End() <= b.End() {
				return // declared in the block
			}
		}
		s := exprString(e)
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	ast.Inspect(b, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.AssignStmt:
			if n.Tok == token.DEFINE {
				return true
			}
			for _, l := range n.Lhs {
				add(l)
			}
		case *ast.IncDecStmt:
			add(n.X)
		}
		return true
	})
	return out
}

func exprString(e ast.Expr) string {
	var b bytes.Buffer
	_ = printer.Fprint(&b, token.NewFileSet(), e)
	return b.String()
}

// rootedAtUI reports whether e is a chain of calls starting with an
// element, as ui.Button(…).Label(…), or a variable holding one.
func (m *migration) rootedAtUI(e ast.Expr) bool {
	for {
		switch x := e.(type) {
		case *ast.Ident:
			return x.Obj != nil && m.elements[x.Obj]
		case *ast.CallExpr:
			if m.rootName(x) != "" {
				return true
			}
			sel, ok := x.Fun.(*ast.SelectorExpr)
			if !ok {
				return false
			}
			e = sel.X
		default:
			return false
		}
	}
}

// renames are the functions of ui that took another name.
var renames = map[string]string{
	"Scroll":   "ScrollView",
	"Grid":     "Box", // a grid by Style's Columns
	"Progress": "ProgressBar",
	// The error boundary of 1.0's first drafts.
	"ErrorBoundary": "Errored",
}

// styleRenames are the names of ui that moved to package style under
// another name.
var styleRenames = map[string]string{
	"BorderSolid":  "Solid",
	"BorderDashed": "Dashed",
}

// goneHints say what replaces names of the old ui that 1.0 does not have.
var goneHints = map[string]string{
	"Local":             "ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup",
	"Handle":            "ui.Handle is gone: an ui.Element lasts as long as the element; keep it with .Ref(&el)",
	"Services":          "ui.Services is gone: take c := ui.Current() before a goroutine starts and change signals in c.Post",
	"DataDragOver":      "ui.DataDragOver is gone: use .OnDataDragOver(func(offer transfer.Offer, over bool) { … })",
	"DropData":          "ui.DropData is gone: use .OnDataDrop(options, func(d transfer.Drop) { … })",
	"FileDragOver":      "ui.FileDragOver is gone: use .OnFileDragOver(func(over bool) { … })",
	"DroppedFiles":      "ui.DroppedFiles is gone: use .OnFileDrop(func(files []string) { … })",
	"ListState":         "ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]",
	"RefreshState":      "ui.RefreshState is gone: .PullToRefresh(refreshing *ui.Signal[bool], fn)",
	"TextLines":         "ui.TextLines is gone: a text with line numbers and gutters is ui/editor's View; to paint beside a text, lay it out with ui.ShapeText",
	"ToastBase":         "ui.ToastBase is gone: ToastViewportBase's toast function gets each toast's ToastParts, and c.AddToast adds one",
	"Modal":             "ui.Modal is gone: use ui.Dialog(open, func(panel ui.Element) { … })",
	"InputEvent":        "ui.InputEvent is gone: use OnPointer (ui.PointerEvent), OnPointerMove, OnKey (ui.KeyEvent), OnScroll and OnTouch",
	"ElementTransition": "transitions are Style's Transition (a *ui.Transition), Enter and Exit in 1.0",
	"TransitionNone":    "transitions are Style's Transition (a *ui.Transition), Enter and Exit in 1.0",
	"GridState":         "ui.GridState is gone: GridView takes items, a key and a cell function; a grid of elements is a Box with Style's Columns",
	"Batch":             "ui.Batch is gone: an event handler's writes apply together as it returns; call ui.Flush() where what follows needs them applied",
	"NewResource":       "ui.NewResource is gone: use ui.NewAsync(source, fetch), read with Get inside ui.Loading and ui.Errored; ui.IsPending and ui.Refresh replace Loading() and Refetch() (docs/ui/data.md)",
	"NewResourceFunc":   "ui.NewResourceFunc is gone: use ui.NewAsyncFunc(source, fetch, equal), read with Get inside ui.Loading and ui.Errored (docs/ui/data.md)",
	"TextObject":        "ui.TextObject is gone: the glyphs of a layout marked Object are the boxes of its inline objects; in a RichText, an element stands among the words in place of an object",
	"Resource":          "ui.Resource is gone: a *ui.Async[T] (ui.NewAsync) is read with Get; Loading and Errored show its first load and its errors (docs/ui/data.md)",
}

// changedHints say how names of the old ui that 1.0 has work now.
var changedHints = map[string]string{
	"ScrollState": "a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)",
}

// methodHints say what replaces methods of the old ui's elements that
// 1.0 does not have.
var methodHints = map[string]string{
	"Wrap":           "",
	"PressedPointer": "PressedPointer is gone: read Pointer and Pressure of .OnPointer's ui.PointerEvent",
	"OnUnmount":      "OnUnmount is gone: call ui.OnCleanup(fn) in the component",
	"Bind":           "Bind is gone: keep the element with .Ref(&el)",
	"Animate":        "animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or set Style.Transition",
	"AnimateTo":      "animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or set Style.Transition",
	"Spring":         "animations keyed on an element are gone: make an animated value once (ui.Spring) or set Style.Transition",
	"Value":          "",
	"InView":         "InView is gone: follow Element.Shown",
	"Basis":          "Basis is gone: set Width (in a row) or Height (in a column), with Grow",
	"Translate":      "transforms are Style's Pose in 1.0 (s.Pose{…}), animated with Style.Transition",
	"Rotate":         "transforms are Style's Pose in 1.0 (s.Pose{…}), animated with Style.Transition",
	"Scale":          "transforms are Style's Pose in 1.0 (s.Pose{…}), animated with Style.Transition",
	"AnimatePose":    "transforms are Style's Pose in 1.0 (s.Pose{…}), animated with Style.Transition",
	"Transition":     "transitions are Style's Transition (a *ui.Transition), Enter and Exit in 1.0",
	"HandleInput":    "HandleInput is gone: use OnPointer, OnPointerMove, OnKey, OnScroll and OnTouch",
	"KeepFocus":      "KeepFocus is not in 1.0 for apps (docs/rfc/porting.md)",
	"TextRanges":     "TextRanges is gone: an editable text with styled runs is ui/richtext's editor, or ui/editor's highlighting for code",
	"TrackLines":     "TrackLines is gone: ui/editor's View has line numbers and gutters",
	"MeasureText":    "MeasureText is gone: lay the text out with ui.ShapeText (p.ShapeText in a Draw) and read its Width and Height",
	"TextLine":       "TextLine is gone: paint the layout with p.TextColored(l, x, y, color, colorAt)",
	"DrawObjects":    "DrawObjects is gone: make the object an element inside the RichText, where it stands among the words, as ui.Box().Style(ui.Style{Width: w, Height: h}).Draw(fn)",
	"TextObjects":    "TextObjects is gone: make each object an element inside the RichText, where it stands among the words",
	"Inline":         "Inline is gone: make the elements inside ui.RichText(func() { … }), where they stand among its words",
	"LinkMenu":       "LinkMenu is gone: give the link, a Text or Link inside the RichText, its own .ContextMenu",
	"LinkTooltip":    "LinkTooltip is gone: give the link, a Text or Link inside the RichText, its own .Tooltip, or wrap it in ui.TooltipBase",
}

// rewriteExprs rewrites calls and selectors: context arguments, moved
// and renamed names, the theme's colors, and fluent styles.
func (m *migration) rewriteExprs() {
	m.rewrite(m.f)
	m.dropThemes()
}

// findLocals finds the local variables holding c.Theme() and elements.
func (m *migration) findLocals() {
	ast.Inspect(m.f, func(n ast.Node) bool {
		as, ok := n.(*ast.AssignStmt)
		if !ok || as.Tok != token.DEFINE || len(as.Lhs) != len(as.Rhs) {
			return true
		}
		for i, rhs := range as.Rhs {
			id, ok := as.Lhs[i].(*ast.Ident)
			if !ok || id.Obj == nil {
				continue
			}
			if call, ok := rhs.(*ast.CallExpr); ok {
				if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Theme" && len(call.Args) == 0 && (m.isContext(sel.X) || m.isCurrent(sel.X)) {
					m.themes[id.Obj] = true
				}
			}
			if name := m.rootName(rhs); name != "" && (elementFuncs[name] || !uiNames[name] && !strings.HasPrefix(name, "New")) {
				m.elements[id.Obj] = true
			}
		}
		return true
	})
}

// dropThemes drops t := c.Theme() where nothing uses t any more.
func (m *migration) dropThemes() {
	m.setParents()
	used := map[*ast.Object]bool{}
	ast.Inspect(m.f, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && id.Obj != nil && m.themes[id.Obj] {
			if as, ok := m.parents[id].(*ast.AssignStmt); ok && as.Tok == token.DEFINE {
				for _, l := range as.Lhs {
					if l == id {
						return true
					}
				}
			}
			used[id.Obj] = true
		}
		return true
	})
	ast.Inspect(m.f, func(n ast.Node) bool {
		b, ok := n.(*ast.BlockStmt)
		if !ok {
			return true
		}
		kept := b.List[:0]
		for _, s := range b.List {
			if as, ok := s.(*ast.AssignStmt); ok && as.Tok == token.DEFINE && len(as.Lhs) == 1 {
				if id, ok := as.Lhs[0].(*ast.Ident); ok && id.Obj != nil && m.themes[id.Obj] && !used[id.Obj] {
					continue
				}
			}
			kept = append(kept, s)
		}
		b.List = kept
		return true
	})
}

// isCurrent reports whether e is ui.Current().
func (m *migration) isCurrent(e ast.Expr) bool {
	call, ok := e.(*ast.CallExpr)
	return ok && len(call.Args) == 0 && m.isUI(call.Fun, "Current")
}

// rewrite rewrites the expressions under n, innermost first.
func (m *migration) rewrite(n ast.Node) {
	replace(n, func(e ast.Expr) ast.Expr {
		switch x := e.(type) {
		case *ast.SelectorExpr:
			return m.rewriteSelector(x)
		case *ast.CallExpr:
			return m.rewriteCall(x)
		case *ast.CompositeLit:
			return m.rewriteSpans(x)
		}
		return e
	})
}

func (m *migration) rewriteSelector(sel *ast.SelectorExpr) ast.Expr {
	// ui.Hex, ui.Center, ui.CursorPointer… → style's.
	if m.isUI(sel, "") {
		name := sel.Sel.Name
		if to, ok := renames[name]; ok {
			sel.Sel = &ast.Ident{Name: to, NamePos: sel.Sel.Pos()}
			return sel
		}
		if to, ok := styleRenames[name]; ok {
			return &ast.SelectorExpr{X: &ast.Ident{Name: m.styleName(), NamePos: sel.Pos()}, Sel: &ast.Ident{Name: to, NamePos: sel.Sel.Pos()}}
		}
		if styleNames[name] && !uiNames[name] {
			return &ast.SelectorExpr{X: &ast.Ident{Name: m.styleName(), NamePos: sel.Pos()}, Sel: sel.Sel}
		}
		return sel
	}
	// t.TextMuted with t := c.Theme(), c.Theme().TextMuted → s.Palette.TextMuted.
	if paletteColors[sel.Sel.Name] {
		theme := false
		switch x := sel.X.(type) {
		case *ast.Ident:
			theme = x.Obj != nil && m.themes[x.Obj]
		case *ast.CallExpr:
			if s, ok := x.Fun.(*ast.SelectorExpr); ok && s.Sel.Name == "Theme" && len(x.Args) == 0 && (m.isContext(s.X) || m.isCurrent(s.X)) {
				theme = true
			}
		}
		if theme {
			return &ast.SelectorExpr{
				X:   &ast.SelectorExpr{X: &ast.Ident{Name: m.styleName(), NamePos: sel.Pos()}, Sel: ast.NewIdent("Palette")},
				Sel: sel.Sel,
			}
		}
	}
	return sel
}

func (m *migration) rewriteCall(call *ast.CallExpr) (out ast.Expr) {
	fun := call.Fun
	if ix, ok := fun.(*ast.IndexExpr); ok {
		fun = ix.X
	}
	// A function of ui: drop the context argument.
	if m.isUI(fun, "") && len(call.Args) > 0 {
		first := call.Args[0]
		switch {
		case m.isContext(first):
			call.Args = call.Args[1:]
		case m.isContextKey(first):
			call.Args = call.Args[1:]
			defer func() {
				key := first.(*ast.CallExpr)
				at := key.Fun.(*ast.SelectorExpr).Sel.Pos()
				out = &ast.CallExpr{
					Fun:    &ast.SelectorExpr{X: out, Sel: &ast.Ident{Name: "Key", NamePos: at}},
					Lparen: key.Lparen, Args: key.Args, Rparen: key.Rparen,
				}
			}()
		}
		name := fun.(*ast.SelectorExpr).Sel.Name
		if name == "RichText" {
			return m.richText(call)
		}
		// ui.Text(fmt.Sprintf(f, args...)) → ui.Textf(f, args...).
		if name == "Text" && len(call.Args) == 1 {
			if inner, ok := call.Args[0].(*ast.CallExpr); ok && len(inner.Args) > 0 && !inner.Ellipsis.IsValid() {
				if s, ok := inner.Fun.(*ast.SelectorExpr); ok && s.Sel.Name == "Sprintf" {
					if id, ok := s.X.(*ast.Ident); ok && id.Name == "fmt" && id.Obj == nil {
						fun.(*ast.SelectorExpr).Sel = &ast.Ident{Name: "Textf", NamePos: fun.(*ast.SelectorExpr).Sel.Pos()}
						call.Args = inner.Args
					}
				}
			}
		}
		m.pointerArgs(call)
		return m.styleChain(call)
	}
	if out, ok := m.richChildren(call); ok {
		return out
	}
	// A function or method of the package taking a context: drop it.
	name := ""
	switch f := fun.(type) {
	case *ast.Ident:
		name = f.Name
	case *ast.SelectorExpr:
		name = f.Sel.Name
	}
	// Any other call: the context goes, as it went from ui's types'
	// methods (Router.View) and from the package's functions.
	args := call.Args[:0]
	for i, arg := range call.Args {
		switch {
		case m.isContext(arg):
			continue
		case m.isContextKey(arg):
			if j, ok := m.facts.funcs[name]; ok && j == i {
				m.todo(call, name+" no longer takes a context: give the key to the element it makes with .Key")
				continue
			}
		}
		args = append(args, arg)
	}
	call.Args = args
	if sel, ok := fun.(*ast.SelectorExpr); ok && m.rootedAtUI(sel.X) {
		return m.styleChain(call)
	}
	return call
}

// pointerArgs leaves a TODO at a call of ui given a pointer: 1.0's
// widgets bind signals.
func (m *migration) pointerArgs(call *ast.CallExpr) {
	fun := call.Fun
	if ix, ok := fun.(*ast.IndexExpr); ok {
		fun = ix.X
	}
	name := fun.(*ast.SelectorExpr).Sel.Name
	for _, arg := range call.Args {
		if u, ok := arg.(*ast.UnaryExpr); ok && u.Op == token.AND {
			if _, lit := u.X.(*ast.CompositeLit); lit {
				continue
			}
			m.todo(call, "ui."+name+" takes a signal in 1.0, not a pointer: keep "+exprString(u.X)+" in a *ui.Signal and pass it")
		}
	}
}

// isContextKey reports whether e is c.Key(k) on a removed context.
func (m *migration) isContextKey(e ast.Expr) bool {
	call, ok := e.(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	return ok && sel.Sel.Name == "Key" && m.isContext(sel.X)
}

// leftovers leaves TODOs at what the rewrite could not migrate: the
// removed context still used for what 1.0's context has not, names and
// methods that went.
func (m *migration) leftovers() {
	ast.Inspect(m.f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.SelectorExpr:
			if m.isContext(x.X) && !contextMethods[x.Sel.Name] {
				hint := "c." + x.Sel.Name + " is not in 1.0's *ui.Context"
				switch x.Sel.Name {
				case "Key":
					hint = "c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For"
				case "Shortcut":
					hint = "c.Shortcut is gone: use ui.Shortcut(mods, key, func() { … })"
				}
				m.todoOnce(x, hint)
			}
			if hint := changedHints[x.Sel.Name]; hint != "" && m.isUI(x, "") {
				m.todoOnce(x, hint)
			}
			if m.isUI(x, "") && !uiNames[x.Sel.Name] {
				hint := goneHints[x.Sel.Name]
				if hint == "" && strings.HasPrefix(x.Sel.Name, "Input") {
					hint = goneHints["InputEvent"]
				}
				if hint == "" {
					hint = "ui." + x.Sel.Name + " is not in 1.0: see docs/ui/migration.md"
				}
				m.todoOnce(x, hint)
			}
		case *ast.CallExpr:
			sel, ok := x.Fun.(*ast.SelectorExpr)
			if !ok || !m.rootedAtUI(sel.X) {
				return true
			}
			name := sel.Sel.Name
			if m.isMethod(name, sel.X) {
				return true
			}
			if hint, ok := pollHints[name]; ok {
				m.todo(x, hint)
				return true
			}
			if _, ok := styleMethods[name]; ok {
				m.todo(x, "."+name+" is a field of ui.Style now: put it in the element's Style where it is made, or give Style a function of the state")
				return true
			}
			hint, ok := methodHints[name]
			if ok && hint == "" {
				return true
			}
			if !ok {
				hint = "." + name + " is not in 1.0: see docs/ui/migration.md"
			}
			m.todoOnce(x, hint)
		}
		return true
	})
}

// flowTODOs points at plain if, for and switch in the migrated views
// that make elements: they run once now.
func (m *migration) flowTODOs() {
	for _, body := range m.migrated {
		m.flowIn(body)
	}
}

func (m *migration) flowIn(n ast.Node) {
	ast.Inspect(n, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncLit:
			// Into the children of elements, not into handlers.
			call, ok := m.parents[x].(*ast.CallExpr)
			if !ok {
				return false
			}
			if sel, ok := call.Fun.(*ast.SelectorExpr); ok && strings.HasPrefix(sel.Sel.Name, "On") || m.isUI(call.Fun, "Shortcut") {
				return false
			}
			return true
		case *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt:
			if m.makesElements(x) {
				kind := map[bool]string{true: "if", false: "loop"}[isIf(x)]
				if _, ok := x.(*ast.SwitchStmt); ok {
					kind = "switch"
				} else if _, ok := x.(*ast.TypeSwitchStmt); ok {
					kind = "switch"
				}
				m.todo(x, "this "+kind+" runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic")
				return false
			}
		}
		return true
	})
}

func isIf(n ast.Node) bool { _, ok := n.(*ast.IfStmt); return ok }

// makesElements reports whether n calls ui's functions outside the
// handlers it holds.
func (m *migration) makesElements(n ast.Node) bool {
	found := false
	ast.Inspect(n, func(x ast.Node) bool {
		if found {
			return false
		}
		if lit, ok := x.(*ast.FuncLit); ok {
			if call, ok := m.parents[lit].(*ast.CallExpr); ok {
				if sel, ok := call.Fun.(*ast.SelectorExpr); ok && strings.HasPrefix(sel.Sel.Name, "On") || m.isUI(call.Fun, "Shortcut") {
					return false
				}
			}
			return true
		}
		if call, ok := x.(*ast.CallExpr); ok {
			fun := call.Fun
			if ix, ok := fun.(*ast.IndexExpr); ok {
				fun = ix.X
			}
			if sel, ok := fun.(*ast.SelectorExpr); ok && m.isUI(sel, "") && sel.Sel.Name != "Current" && token.IsExported(sel.Sel.Name) {
				if r := sel.Sel.Name[0]; r >= 'A' && r <= 'Z' && !styleNames[sel.Sel.Name] {
					found = true
				}
			}
		}
		return true
	})
	return found
}

// takeCurrent declares c := ui.Current() in the functions that lost
// their context parameter and still use it.
func (m *migration) takeCurrent() {
	for body, name := range m.current {
		uses := false
		ast.Inspect(body, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && id.Name == name && id.Obj != nil && m.ctx[id.Obj] {
				uses = true
			}
			return !uses
		})
		if !uses {
			continue
		}
		decl := &ast.AssignStmt{
			Lhs: []ast.Expr{ast.NewIdent(name)},
			Tok: token.DEFINE,
			Rhs: []ast.Expr{&ast.CallExpr{Fun: &ast.SelectorExpr{X: ast.NewIdent(m.ui), Sel: ast.NewIdent("Current")}}},
		}
		if len(body.List) > 0 {
			decl.Lhs[0].(*ast.Ident).NamePos = body.List[0].Pos()
		}
		body.List = append([]ast.Stmt{decl}, body.List...)
	}
}

// fixImports adds package style's import as it is used, and removes the
// imports nothing uses any more, in every import declaration of the file.
func (m *migration) fixImports() {
	after := importUses(m.f)
	var first, beside *ast.GenDecl // the first import declaration, ui's
	at := token.NoPos              // where ui's import was
	var decls []ast.Decl
	for _, decl := range m.f.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.IMPORT {
			decls = append(decls, decl)
			continue
		}
		kept := gd.Specs[:0]
		for _, spec := range gd.Specs {
			im := spec.(*ast.ImportSpec)
			path, _ := strconv.Unquote(im.Path.Value)
			if path == uiPath {
				beside, at = gd, im.Pos()
			}
			name := filepath.Base(path)
			if im.Name != nil {
				name = im.Name.Name
			}
			if name != "_" && name != "." && m.usedBefore[name] > 0 && after[name] == 0 {
				continue
			}
			kept = append(kept, spec)
		}
		gd.Specs = kept
		if first == nil {
			first = gd
		}
		// A declaration left empty goes, unless style's import goes in.
		if len(kept) > 0 || gd == beside {
			decls = append(decls, gd)
		}
	}
	m.f.Decls = decls
	if m.styleUsed && importName(m.f, stylePath) == "" {
		gd := beside
		if gd == nil {
			gd = first
		}
		if gd == nil {
			gd = &ast.GenDecl{Tok: token.IMPORT, TokPos: m.f.Name.End()}
			m.f.Decls = append([]ast.Decl{gd}, m.f.Decls...)
		}
		spec := &ast.ImportSpec{Path: &ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(stylePath)}}
		if m.style != "style" {
			spec.Name = ast.NewIdent(m.style)
		}
		// Where ui's import is or was, so that it sorts into its group.
		i := len(gd.Specs)
		if at.IsValid() && gd == beside {
			i = 0
			for i < len(gd.Specs) && gd.Specs[i].Pos() < at {
				i++
			}
			spec.Path.ValuePos = at
		} else if i > 0 {
			spec.Path.ValuePos = gd.Specs[i-1].End()
		} else {
			spec.Path.ValuePos = gd.TokPos
		}
		if spec.Name != nil {
			spec.Name.NamePos = spec.Path.ValuePos
		}
		gd.Specs = append(gd.Specs[:i:i], append([]ast.Spec{spec}, gd.Specs[i:]...)...)
		if gd.Lparen == token.NoPos && len(gd.Specs) > 1 {
			gd.Lparen, gd.Rparen = gd.Pos(), gd.End()
		}
	}
	// Remove the empty declarations (ui's, when style's did not go in).
	decls = m.f.Decls[:0]
	m.f.Imports = nil
	for _, decl := range m.f.Decls {
		if gd, ok := decl.(*ast.GenDecl); ok && gd.Tok == token.IMPORT {
			if len(gd.Specs) == 0 {
				continue
			}
			for _, s := range gd.Specs {
				m.f.Imports = append(m.f.Imports, s.(*ast.ImportSpec))
			}
		}
		decls = append(decls, decl)
	}
	m.f.Decls = decls
}

var sentinelLine = regexp.MustCompile(`^(\s*)` + sentinel + `\((".*")\)\s*$`)

// print formats the file, writes the TODOs as comments before their
// statements (once: one written already stays alone), and lists them.
func (m *migration) print() ([]byte, []string, error) {
	for stmt, texts := range m.todos {
		list := m.listOf(stmt)
		if list == nil {
			continue
		}
		for i, s := range *list {
			if s != stmt {
				continue
			}
			var add []ast.Stmt
			for _, t := range texts {
				add = append(add, &ast.ExprStmt{X: &ast.CallExpr{
					Fun:  &ast.Ident{Name: sentinel, NamePos: stmt.Pos()},
					Args: []ast.Expr{&ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(t), ValuePos: stmt.Pos()}},
				}})
			}
			*list = append((*list)[:i:i], append(add, (*list)[i:]...)...)
			break
		}
	}
	var out bytes.Buffer
	if err := (&printer.Config{Mode: printer.UseSpaces | printer.TabIndent, Tabwidth: 8}).Fprint(&out, m.fs, m.f); err != nil {
		return nil, nil, err
	}
	src, err := format.Source(out.Bytes())
	if err != nil {
		return nil, nil, err
	}
	lines := strings.Split(string(src), "\n")
	var kept []string
	for i, line := range lines {
		g := sentinelLine.FindStringSubmatch(line)
		if g == nil {
			kept = append(kept, line)
			continue
		}
		text, _ := strconv.Unquote(g[2])
		comment := g[1] + "// " + todoPrefix + text
		if written(lines, kept, i, todoPrefix+text) {
			continue
		}
		kept = append(kept, comment)
	}
	// A statement dropped first in a block leaves no blank line.
	tidy := kept[:0]
	for i, line := range kept {
		if line == "" && i > 0 && strings.HasSuffix(kept[i-1], "{") && i+1 < len(kept) && kept[i+1] != "" {
			continue
		}
		tidy = append(tidy, line)
	}
	src = []byte(strings.Join(tidy, "\n"))
	if len(m.declTodos) > 0 {
		var err error
		if src, err = m.declComments(src); err != nil {
			return nil, nil, err
		}
	}
	var notes []string
	for i, line := range strings.Split(string(src), "\n") {
		if _, text, ok := strings.Cut(line, "// "+todoPrefix); ok {
			notes = append(notes, strconv.Itoa(i+1)+": "+text)
		}
	}
	return src, notes, nil
}

// written reports whether the comment lines next to the sentinel at
// lines[i] (those kept above, those below) hold text already.
func written(lines, kept []string, i int, text string) bool {
	for j := len(kept) - 1; j >= 0; j-- {
		l := strings.TrimSpace(kept[j])
		if !strings.HasPrefix(l, "//") {
			break
		}
		if strings.TrimSpace(strings.TrimPrefix(l, "//")) == text {
			return true
		}
	}
	for j := i + 1; j < len(lines); j++ {
		l := strings.TrimSpace(lines[j])
		if sentinelLine.MatchString(lines[j]) {
			continue
		}
		if !strings.HasPrefix(l, "//") {
			break
		}
		if strings.TrimSpace(strings.TrimPrefix(l, "//")) == text {
			return true
		}
	}
	return false
}

// listOf returns the list of statements holding stmt.
func (m *migration) listOf(stmt ast.Stmt) *[]ast.Stmt {
	switch p := m.parents[stmt].(type) {
	case *ast.BlockStmt:
		return &p.List
	case *ast.CaseClause:
		return &p.Body
	case *ast.CommClause:
		return &p.Body
	}
	return nil
}

// declDoc returns a declaration's doc comment.
func declDoc(d ast.Decl) *ast.CommentGroup {
	switch d := d.(type) {
	case *ast.FuncDecl:
		return d.Doc
	case *ast.GenDecl:
		return d.Doc
	}
	return nil
}

// declComments writes the TODOs of declarations of the top level before
// them (and their doc comments) in src, the file printed: its
// declarations are the file's, in the same order.
func (m *migration) declComments(src []byte) ([]byte, error) {
	fs := token.NewFileSet()
	printed, err := parser.ParseFile(fs, "", src, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(string(src), "\n")
	type insert struct {
		line  int
		texts []string
	}
	var inserts []insert
	for i, decl := range m.f.Decls {
		texts := m.declTodos[decl]
		if len(texts) == 0 || i >= len(printed.Decls) {
			continue
		}
		d := printed.Decls[i]
		at := d.Pos()
		var doc string
		if g := declDoc(d); g != nil {
			at, doc = g.Pos(), g.Text()
		}
		var add []string
		for _, t := range texts {
			if !strings.Contains(doc, todoPrefix+t) {
				add = append(add, "// "+todoPrefix+t)
			}
		}
		if len(add) > 0 {
			line := fs.Position(at).Line - 1
			if line > 0 && strings.TrimSpace(lines[line-1]) != "" && !strings.HasPrefix(strings.TrimSpace(lines[line-1]), "//") {
				add = append([]string{""}, add...)
			}
			inserts = append(inserts, insert{line, add})
		}
	}
	for k := len(inserts) - 1; k >= 0; k-- {
		in := inserts[k]
		lines = append(lines[:in.line:in.line], append(in.texts, lines[in.line:]...)...)
	}
	return []byte(strings.Join(lines, "\n")), nil
}
