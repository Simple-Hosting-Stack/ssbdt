package deployeditor

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Simple-Hosting-Stack/ssbdt/internal/deployconfig"
	"github.com/gdamore/tcell/v2"
)

type harness struct {
	t      *testing.T
	e      *editor
	screen tcell.SimulationScreen
	done   chan struct{} // closed when the app exits
	err    error         // result of Run, valid once done is closed
}

func start(t *testing.T, path string) *harness {
	t.Helper()
	doc, err := openDocument(path)
	if err != nil {
		t.Fatal(err)
	}
	screen := tcell.NewSimulationScreen("UTF-8")
	h := &harness{t: t, e: newEditor(doc), screen: screen, done: make(chan struct{})}
	h.e.app.SetScreen(screen)
	screen.SetSize(100, 35)
	go func() {
		h.err = h.e.app.Run()
		close(h.done)
	}()
	h.sync()
	return h
}

// sync waits until previously queued events have been handled.
func (h *harness) sync() {
	time.Sleep(20 * time.Millisecond)
	drawn := make(chan struct{})
	go func() { // never returns if the app has already stopped
		h.e.app.QueueUpdateDraw(func() {})
		close(drawn)
	}()
	select {
	case <-drawn:
	case <-h.done:
	case <-time.After(5 * time.Second):
		h.t.Fatal("editor stopped responding")
	}
}

func (h *harness) key(keys ...tcell.Key) {
	for _, k := range keys {
		h.e.app.QueueEvent(tcell.NewEventKey(k, 0, tcell.ModNone))
		h.sync()
	}
}

func (h *harness) typeText(text string) {
	for _, r := range text {
		h.e.app.QueueEvent(tcell.NewEventKey(tcell.KeyRune, r, tcell.ModNone))
	}
	h.sync()
}

func (h *harness) wantStopped() {
	h.t.Helper()
	select {
	case <-h.done:
		if h.err != nil {
			h.t.Fatal(h.err)
		}
	case <-time.After(2 * time.Second):
		h.t.Fatal("editor did not exit")
	}
}

func TestCreateFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "deploy.toml")
	h := start(t, path)

	// Application settings.
	h.key(tcell.KeyEnter)
	h.typeText("demo")
	h.key(tcell.KeyTab)
	h.typeText(" ") // Use Taskfile
	h.key(tcell.KeyTab, tcell.KeyTab)
	h.typeText("build")
	h.key(tcell.KeyEnter)
	h.typeText("test")
	h.key(tcell.KeyEscape)

	// A local script, then a remote server.
	h.key(tcell.KeyDown)
	h.typeText("a")
	h.typeText("dev")
	h.key(tcell.KeyEnter)
	h.typeText("echo hi")
	h.key(tcell.KeyEscape)
	h.key(tcell.KeyDown, tcell.KeyDown, tcell.KeyDown, tcell.KeyDown) // to Remote servers
	h.typeText("a")
	h.typeText("prod")
	h.key(tcell.KeyEnter)
	h.typeText("web1")
	h.key(tcell.KeyTab)
	h.typeText("/srv/app")
	h.key(tcell.KeyCtrlS, tcell.KeyCtrlQ)
	h.wantStopped()

	cfg, err := deployconfig.LoadDeployConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if c := cfg.Config; c.AppName != "demo" || !c.UseTaskfile || c.UseMakefile || !slices.Equal(c.BuildTasks, []string{"build", "test"}) {
		t.Errorf("app config: %+v", c)
	}
	if got := cfg.LocalScript["dev"].Commands; !slices.Equal(got, []string{"echo hi"}) {
		t.Errorf("local script: %q", got)
	}
	if got := cfg.RemoteConfig["prod"]; got.SSHConnectionName != "web1" || got.RemoteFolder != "/srv/app" {
		t.Errorf("remote: %+v", got)
	}
}

func TestRenameDeleteAndUnsavedPrompt(t *testing.T) {
	path := filepath.Join(t.TempDir(), "deploy.toml")
	original := "[local-script.a]\ncommands = ['one']\n[local-script.b]\ncommands = ['two']\n"
	if err := os.WriteFile(path, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}
	h := start(t, path)

	h.key(tcell.KeyDown, tcell.KeyDown) // entry a
	h.typeText("r")
	h.key(tcell.KeyBackspace2)
	h.typeText("b")
	h.key(tcell.KeyEnter) // duplicate name is refused
	h.key(tcell.KeyBackspace2)
	h.typeText("c")
	h.key(tcell.KeyEnter)
	h.typeText("d")
	h.key(tcell.KeyTab, tcell.KeyEnter) // Delete

	// Ctrl-C must prompt instead of discarding; the first button cancels.
	h.key(tcell.KeyCtrlC, tcell.KeyEnter)
	h.key(tcell.KeyCtrlQ, tcell.KeyTab, tcell.KeyTab, tcell.KeyEnter) // Discard
	h.wantStopped()

	if names := h.e.names(sectionLocal); !slices.Equal(names, []string{"b"}) {
		t.Errorf("names: %v", names)
	}
	if data, _ := os.ReadFile(path); string(data) != original {
		t.Errorf("file changed despite discard:\n%s", data)
	}
}

func TestOpenDocument(t *testing.T) {
	write := func(content string) string {
		path := filepath.Join(t.TempDir(), "deploy.toml")
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}

	doc, err := openDocument(write(""))
	if err != nil || doc.cfg == nil || doc.dirty() {
		t.Fatalf("empty file: %+v, %v", doc, err)
	}

	doc, err = openDocument(write("[config]\napp-name = 'x' # why\nbogus = 1\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(doc.warnings, "\n"); !strings.Contains(got, "config.bogus") || !strings.Contains(got, "comments") {
		t.Errorf("warnings: %q", got)
	}

	if _, err := openDocument(write("[config\n")); err == nil {
		t.Error("invalid file opened without error")
	}
}
