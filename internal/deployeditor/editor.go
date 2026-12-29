package deployeditor

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/Simple-Hosting-Stack/ssbdt/internal/deployconfig"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type section int

const (
	sectionApp section = iota
	sectionLocal
	sectionServer
	sectionPreVersion
	sectionPostVersion
	sectionRemote
)

var sectionTitles = map[section]string{
	sectionApp:         "Application",
	sectionLocal:       "Local scripts",
	sectionServer:      "Server scripts",
	sectionPreVersion:  "Preversion scripts",
	sectionPostVersion: "Postversion scripts",
	sectionRemote:      "Remote servers",
}

// nodeRef identifies what a tree node stands for. An empty name refers to the
// section itself.
type nodeRef struct {
	section section
	name    string
}

const (
	treeHelp = "Enter edit  a add  r rename  d delete  Ctrl-S save  Ctrl-Q quit"
	formHelp = "Tab next field  Esc back to list  Ctrl-S save  Ctrl-Q quit"

	pageMain   = "main"
	pageDialog = "dialog"
)

type editor struct {
	doc *document

	app    *tview.Application
	pages  *tview.Pages
	tree   *tview.TreeView
	detail *tview.Pages
	form   *tview.Form // nil when the detail pane shows only text
	shown  nodeRef     // what the detail pane is showing
	status *tview.TextView

	message string // result of the last action, shown in the status bar
}

// Run edits the deployment file at path until the user quits.
func Run(path string) error {
	doc, err := openDocument(path)
	if err != nil {
		return err
	}

	e := newEditor(doc)
	e.app.EnableMouse(true).EnablePaste(true)
	return e.app.Run()
}

func newEditor(doc *document) *editor {
	e := &editor{
		doc:    doc,
		app:    tview.NewApplication(),
		pages:  tview.NewPages(),
		tree:   tview.NewTreeView(),
		detail: tview.NewPages(),
		status: tview.NewTextView().SetDynamicColors(true),
	}

	e.tree.SetTopLevel(1).SetBorder(true).SetTitle(" Sections ")
	e.tree.SetChangedFunc(func(node *tview.TreeNode) {
		// The tree also reports nodes selected by rebuildTree, on its next
		// draw. Rebuilding the form then would take the focus away from it.
		if r := ref(node); r != e.shown {
			e.showDetail(r)
		}
	})
	e.tree.SetSelectedFunc(func(*tview.TreeNode) { e.focusForm() })
	e.tree.SetInputCapture(e.treeKeys)
	e.tree.SetFocusFunc(e.updateStatus)

	body := tview.NewFlex().
		AddItem(e.tree, 30, 0, true).
		AddItem(e.detail, 0, 1, false)
	layout := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(body, 0, 1, true).
		AddItem(e.status, 2, 0, false)
	e.pages.AddPage(pageMain, layout, true, true)

	e.app.SetRoot(e.pages, true).SetFocus(e.tree)
	e.app.SetInputCapture(e.globalKeys)

	e.rebuildTree(nodeRef{section: sectionApp})
	if len(doc.warnings) > 0 {
		e.showDialog("Saving will change this file:\n\n"+strings.Join(doc.warnings, "\n"), []string{"OK"}, nil)
	}
	return e
}

func ref(node *tview.TreeNode) nodeRef {
	r, _ := node.GetReference().(nodeRef)
	return r
}

// scripts returns the script map edited by a section, or nil if the section
// does not hold scripts.
func (e *editor) scripts(s section) *map[string]deployconfig.ScriptConfig {
	cfg := e.doc.cfg
	switch s {
	case sectionLocal:
		return &cfg.LocalScript
	case sectionServer:
		return &cfg.ServerScript
	case sectionPreVersion:
		return &cfg.PreVersionScript
	case sectionPostVersion:
		return &cfg.PostVersionScript
	}
	return nil
}

func (e *editor) names(s section) []string {
	if scripts := e.scripts(s); scripts != nil {
		return slices.Sorted(maps.Keys(*scripts))
	}
	if s == sectionRemote {
		return slices.Sorted(maps.Keys(e.doc.cfg.RemoteConfig))
	}
	return nil
}

// rebuildTree recreates the tree from the configuration and selects a node.
func (e *editor) rebuildTree(selected nodeRef) {
	root := tview.NewTreeNode("")
	var current *tview.TreeNode

	add := func(parent *tview.TreeNode, label string, r nodeRef) *tview.TreeNode {
		node := tview.NewTreeNode(tview.Escape(label)).SetReference(r)
		parent.AddChild(node)
		if r == selected {
			current = node
		}
		return node
	}

	for _, s := range []section{sectionApp, sectionLocal, sectionServer, sectionPreVersion, sectionPostVersion, sectionRemote} {
		parent := add(root, sectionTitles[s], nodeRef{section: s})
		parent.SetColor(tcell.ColorYellow)
		for _, name := range e.names(s) {
			add(parent, name, nodeRef{section: s, name: name})
		}
	}

	e.tree.SetRoot(root).SetCurrentNode(current)
	e.showDetail(selected)
}

func (e *editor) selected() nodeRef {
	return ref(e.tree.GetCurrentNode())
}

func (e *editor) showDetail(r nodeRef) {
	e.form, e.shown = nil, r
	var view tview.Primitive
	title := sectionTitles[r.section]

	switch {
	case r.section == sectionApp:
		e.form = e.appForm()
	case r.name == "":
		view = tview.NewTextView().SetText(fmt.Sprintf("\nPress a to add an entry to %s.", title))
	case r.section == sectionRemote:
		e.form = e.remoteForm(r.name)
		title += ": " + r.name
	default:
		e.form = e.scriptForm(r.section, r.name)
		title += ": " + r.name
	}

	if e.form != nil {
		e.form.SetCancelFunc(func() { e.app.SetFocus(e.tree) })
		e.form.SetFocusFunc(e.updateStatus)
		view = e.form
	}

	box := view.(interface {
		SetBorder(bool) *tview.Box
		SetTitle(string) *tview.Box
	})
	box.SetBorder(true)
	box.SetTitle(" " + tview.Escape(title) + " ")

	e.detail.RemovePage(pageMain)
	e.detail.AddPage(pageMain, view, true, true)
	e.updateStatus()
}

func (e *editor) appForm() *tview.Form {
	c := &e.doc.cfg.Config
	form := tview.NewForm()
	e.addInput(form, "Application name", c.AppName, func(v string) { c.AppName = v })
	e.addCheckbox(form, "Use Taskfile", c.UseTaskfile, func(v bool) { c.UseTaskfile = v })
	e.addCheckbox(form, "Use Makefile", c.UseMakefile, func(v bool) { c.UseMakefile = v })
	e.addList(form, "Build tasks", c.BuildTasks, 4, func(v []string) { c.BuildTasks = v })
	e.addList(form, "Publish tasks", c.PublishTasks, 4, func(v []string) { c.PublishTasks = v })
	e.addInput(form, "Publish folder", c.PublishFolder, func(v string) { c.PublishFolder = v })
	return form
}

func (e *editor) scriptForm(s section, name string) *tview.Form {
	scripts := *e.scripts(s)

	form := tview.NewForm()
	e.addList(form, "Commands", scripts[name].Commands, 12, func(v []string) {
		script := scripts[name]
		script.Commands = v
		scripts[name] = script
	})
	return form
}

func (e *editor) remoteForm(name string) *tview.Form {
	remotes := e.doc.cfg.RemoteConfig
	update := func(change func(*deployconfig.RemoteConfig)) {
		remote := remotes[name]
		change(&remote)
		remotes[name] = remote
	}

	remote := remotes[name]
	form := tview.NewForm()
	e.addInput(form, "SSH connection", remote.SSHConnectionName, func(v string) {
		update(func(r *deployconfig.RemoteConfig) { r.SSHConnectionName = v })
	})
	e.addInput(form, "Remote folder", remote.RemoteFolder, func(v string) {
		update(func(r *deployconfig.RemoteConfig) { r.RemoteFolder = v })
	})
	e.addCheckbox(form, "Versioned deploys", remote.IsVersioned, func(v bool) {
		update(func(r *deployconfig.RemoteConfig) { r.IsVersioned = v })
	})
	return form
}

func (e *editor) addInput(form *tview.Form, label, value string, set func(string)) {
	form.AddInputField(label, value, 0, nil, func(text string) {
		set(text)
		e.changed()
	})
}

func (e *editor) addCheckbox(form *tview.Form, label string, value bool, set func(bool)) {
	form.AddCheckbox(label, value, func(checked bool) {
		set(checked)
		e.changed()
	})
}

// addList edits a string slice as a text area holding one item per line.
func (e *editor) addList(form *tview.Form, label string, values []string, height int, set func([]string)) {
	form.AddTextArea(label+" (one per line)", strings.Join(values, "\n"), 0, height, 0, func(text string) {
		set(splitLines(text))
		e.changed()
	})
}

func splitLines(text string) []string {
	lines := []string{}
	for line := range strings.SplitSeq(text, "\n") {
		if strings.TrimSpace(line) != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

func (e *editor) changed() {
	e.message = ""
	e.updateStatus()
}

func (e *editor) updateStatus() {
	state := ""
	switch {
	case e.doc.dirty():
		state = "[yellow]modified[-]"
	case e.doc.isNew:
		state = "[yellow]new file[-]"
	}

	help := formHelp
	if e.tree.HasFocus() {
		help = treeHelp
	}
	e.status.SetText(fmt.Sprintf(" %s  %s  %s\n %s", tview.Escape(e.doc.path), state, e.message, help))
}

func (e *editor) focusForm() {
	if e.form != nil {
		e.form.SetFocus(0)
		e.app.SetFocus(e.form)
	}
}

func (e *editor) dialogOpen() bool {
	return e.pages.HasPage(pageDialog)
}

func (e *editor) globalKeys(event *tcell.EventKey) *tcell.EventKey {
	switch event.Key() {
	case tcell.KeyCtrlS:
		if !e.dialogOpen() {
			e.save()
		}
		return nil
	case tcell.KeyCtrlQ, tcell.KeyCtrlC:
		// Ctrl-C would otherwise exit and silently discard changes.
		if !e.dialogOpen() {
			e.quit()
		}
		return nil
	}
	return event
}

func (e *editor) treeKeys(event *tcell.EventKey) *tcell.EventKey {
	switch {
	case event.Key() == tcell.KeyEscape:
		e.quit()
	case event.Key() == tcell.KeyTab:
		e.focusForm()
	case event.Rune() == 'a':
		e.addEntry()
	case event.Rune() == 'r':
		e.renameEntry()
	case event.Rune() == 'd' || event.Key() == tcell.KeyDelete:
		e.deleteEntry()
	default:
		return event
	}
	return nil
}

func (e *editor) save() {
	if err := e.doc.save(); err != nil {
		e.showDialog("Could not save:\n"+err.Error(), []string{"OK"}, nil)
		return
	}
	e.message = "[green]saved[-]"
	e.updateStatus()
}

func (e *editor) quit() {
	if !e.doc.dirty() {
		e.app.Stop()
		return
	}
	e.showDialog("There are unsaved changes.", []string{"Cancel", "Save and quit", "Discard"}, func(button string) {
		switch button {
		case "Save and quit":
			e.save()
			if !e.dialogOpen() { // save succeeded
				e.app.Stop()
			}
		case "Discard":
			e.app.Stop()
		}
	})
}

func (e *editor) addEntry() {
	s := e.selected().section
	if s == sectionApp {
		e.message = "select a script or server section to add to"
		e.updateStatus()
		return
	}

	e.promptName("Add to "+sectionTitles[s], "", s, func(name string) {
		if scripts := e.scripts(s); scripts != nil {
			put(scripts, name, deployconfig.ScriptConfig{Commands: []string{}})
		} else {
			put(&e.doc.cfg.RemoteConfig, name, deployconfig.RemoteConfig{})
		}
		e.rebuildTree(nodeRef{s, name})
		e.focusForm()
	})
}

func (e *editor) renameEntry() {
	r := e.selected()
	if r.name == "" {
		return
	}

	e.promptName("Rename "+r.name, r.name, r.section, func(name string) {
		if scripts := e.scripts(r.section); scripts != nil {
			rename(*scripts, r.name, name)
		} else {
			rename(e.doc.cfg.RemoteConfig, r.name, name)
		}
		e.rebuildTree(nodeRef{r.section, name})
	})
}

func (e *editor) deleteEntry() {
	r := e.selected()
	if r.name == "" {
		return
	}

	e.showDialog(fmt.Sprintf("Delete %q from %s?", r.name, sectionTitles[r.section]), []string{"Cancel", "Delete"}, func(button string) {
		if button != "Delete" {
			return
		}
		if scripts := e.scripts(r.section); scripts != nil {
			delete(*scripts, r.name)
		} else {
			delete(e.doc.cfg.RemoteConfig, r.name)
		}
		e.message = ""
		e.rebuildTree(nodeRef{section: r.section})
	})
}

func put[V any](m *map[string]V, key string, value V) {
	if *m == nil {
		*m = map[string]V{}
	}
	(*m)[key] = value
}

func rename[V any](m map[string]V, from, to string) {
	value := m[from]
	delete(m, from)
	m[to] = value
}

// showDialog shows a modal dialog; done runs after it has closed.
func (e *editor) showDialog(text string, buttons []string, done func(button string)) {
	modal := tview.NewModal().SetText(tview.Escape(text)).AddButtons(buttons)
	modal.SetDoneFunc(func(_ int, button string) {
		e.closeDialog()
		if done != nil {
			done(button)
		}
	})
	e.pages.AddPage(pageDialog, modal, true, true)
	e.app.SetFocus(modal)
}

func (e *editor) closeDialog() {
	e.pages.RemovePage(pageDialog)
	e.app.SetFocus(e.tree)
}

// promptName asks for an entry name that is not yet used in the section.
func (e *editor) promptName(title, initial string, s section, done func(name string)) {
	input := tview.NewInputField().SetLabel("Name: ").SetText(initial)
	input.SetBorder(true).SetTitle(" " + tview.Escape(title) + " ")
	input.SetDoneFunc(func(key tcell.Key) {
		if key == tcell.KeyEscape {
			e.closeDialog()
			return
		}
		if key != tcell.KeyEnter {
			return
		}
		name := strings.TrimSpace(input.GetText())
		switch {
		case name == "":
			input.SetTitle(" A name is required ")
		case name != initial && slices.Contains(e.names(s), name):
			input.SetTitle(" That name is already used ")
		default:
			e.closeDialog()
			e.message = ""
			done(name)
		}
	})

	// Center the input over the main layout.
	row := tview.NewFlex().
		AddItem(nil, 0, 1, false).
		AddItem(input, 50, 0, true).
		AddItem(nil, 0, 1, false)
	column := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nil, 0, 1, false).
		AddItem(row, 3, 0, true).
		AddItem(nil, 0, 1, false)

	e.pages.AddPage(pageDialog, column, true, true)
	e.app.SetFocus(input)
}
