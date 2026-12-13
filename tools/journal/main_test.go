package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestEditorPreferenceSurvivesRegistryChanges(t *testing.T) {
	root := t.TempDir()
	t.Setenv("JOURNAL_CONFIG_DIR", filepath.Join(root, "config"))
	if err := setEditorPreference(`"/path with spaces/editor" --wait`); err != nil {
		t.Fatal(err)
	}
	if err := rememberProject(filepath.Join(root, "journal")); err != nil {
		t.Fatal(err)
	}
	registry, err := loadRegistry()
	if err != nil || registry.Editor != `"/path with spaces/editor" --wait` {
		t.Fatalf("editor preference lost: %+v, %v", registry, err)
	}
	if got, err := preferredEditor("explicit"); err != nil || got != "explicit" {
		t.Fatalf("explicit editor = %q, %v", got, err)
	}
	if got, err := preferredEditor(""); err != nil || got != registry.Editor {
		t.Fatalf("configured editor = %q, %v", got, err)
	}
	if err := setEditorPreference(`"unclosed`); err == nil {
		t.Fatal("invalid editor accepted")
	}
}

func TestTemplateDefaultCopyNeverOverwrites(t *testing.T) {
	project, err := initProject(filepath.Join(t.TempDir(), "journal"))
	if err != nil {
		t.Fatal(err)
	}
	original := filepath.Join(project, "templates", "meeting.typ")
	if err := os.WriteFile(original, []byte("custom notes"), 0o644); err != nil {
		t.Fatal(err)
	}
	copyPath, err := writeDefaultTemplate(project, "meeting")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := writeDefaultTemplate(project, "meeting"); err == nil {
		t.Fatal("overwriting default copy should fail")
	}
	data, err := os.ReadFile(original)
	if err != nil || string(data) != "custom notes" {
		t.Fatalf("customization changed: %q, %v", data, err)
	}
	data, err = os.ReadFile(copyPath)
	if err != nil || string(data) != scaffold("meeting") {
		t.Fatalf("incorrect default copy: %v", err)
	}
}

func TestDiscoverEntriesSortsAndSearchesWithoutTemporaryFiles(t *testing.T) {
	project, err := initProject(filepath.Join(t.TempDir(), "journal"))
	if err != nil {
		t.Fatal(err)
	}
	first, err := createEntry(project, "Alpha", "notes", "", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	second, err := createEntry(project, "Beta", "notes", "", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(first, []byte("Distinctive finding"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "entries", ".satz-template-check-hidden.typ"), []byte("distinctive"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(first, time.Now().Add(-time.Hour), time.Now().Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(second, time.Now(), time.Now()); err != nil {
		t.Fatal(err)
	}
	entries, err := discoverEntries(project, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 3 || entries[0].Path != second {
		t.Fatalf("unexpected entries: %+v", entries)
	}
	matches, err := discoverEntries(project, "DISTINCTIVE")
	if err != nil || len(matches) != 1 || matches[0].Path != first {
		t.Fatalf("unexpected matches: %+v, %v", matches, err)
	}
}

func TestJournalDetailsCountFilesAndUseModificationTime(t *testing.T) {
	project, err := initProject(filepath.Join(t.TempDir(), "journal"))
	if err != nil {
		t.Fatal(err)
	}
	stamp := time.Date(2025, 4, 3, 12, 0, 0, 0, time.Local)
	entries, err := os.ReadDir(filepath.Join(project, "entries"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(filepath.Join(project, "entries", entries[0].Name()), stamp, stamp); err != nil {
		t.Fatal(err)
	}
	got := journalDetails(project)
	if !strings.Contains(got, "1 entry") || !strings.Contains(got, "2025-04-03") {
		t.Fatalf("details = %q", got)
	}
}

func TestChooseJournalOffersRegisteredProjects(t *testing.T) {
	root := t.TempDir()
	t.Setenv("JOURNAL_CONFIG_DIR", filepath.Join(root, "config"))
	first, err := initProject(filepath.Join(root, "First"))
	if err != nil {
		t.Fatal(err)
	}
	second, err := initProject(filepath.Join(root, "Second"))
	if err != nil {
		t.Fatal(err)
	}
	if err := rememberProject(first); err != nil {
		t.Fatal(err)
	}
	if err := rememberProject(second); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	selected, err := chooseJournal(bufio.NewReader(strings.NewReader("2\n")), &output)
	if err != nil || selected != first {
		t.Fatalf("selected %q: %v", selected, err)
	}
	if !strings.Contains(output.String(), "First") || !strings.Contains(output.String(), "Second") {
		t.Fatalf("missing choices: %s", &output)
	}
	registry, err := loadRegistry()
	if err != nil || registry.Journals[0].Path != second {
		t.Fatalf("chooser changed recent journal before entry creation: %+v %v", registry, err)
	}
}

func TestChooseJournalMissingPathIsNotSelected(t *testing.T) {
	root := t.TempDir()
	t.Setenv("JOURNAL_CONFIG_DIR", filepath.Join(root, "config"))
	if err := rememberProject(filepath.Join(root, "missing")); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	_, err := chooseJournal(bufio.NewReader(strings.NewReader("1\n")), &output)
	if err == nil || !strings.Contains(err.Error(), "unavailable") {
		t.Fatalf("expected missing journal error: %v", err)
	}
}

func TestChooserReconnectsSingleMovedJournal(t *testing.T) {
	root := t.TempDir()
	t.Setenv("JOURNAL_CONFIG_DIR", filepath.Join(root, "config"))
	old, err := initProject(filepath.Join(root, "old"))
	if err != nil {
		t.Fatal(err)
	}
	if err := rememberProject(old); err != nil {
		t.Fatal(err)
	}
	moved := filepath.Join(root, "moved")
	if err := os.Rename(old, moved); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	got, err := chooseJournal(bufio.NewReader(strings.NewReader("r\n"+moved+"\n")), &output)
	if err != nil || got != moved {
		t.Fatalf("reconnect = %q, %v", got, err)
	}
	registry, err := loadRegistry()
	if err != nil || len(registry.Journals) != 1 || registry.Journals[0].Path != moved {
		t.Fatalf("registry = %+v, %v", registry, err)
	}
}

func setTestHome(t *testing.T, home string) {
	t.Helper()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
}

func TestManageJournalPromptExpandsHomePath(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatal(err)
	}
	setTestHome(t, home)
	t.Setenv("JOURNAL_CONFIG_DIR", filepath.Join(root, "config"))
	var output bytes.Buffer
	want := filepath.Join(home, "Created")
	got, err := chooseJournalMode(bufio.NewReader(strings.NewReader("c\n~\nCreated\n")), &output, true)
	if err != nil || got != want {
		t.Fatalf("create from home path = %q, %v; want %q", got, err, want)
	}
	if _, err := os.Stat(filepath.Join(want, "main.typ")); err != nil {
		t.Fatalf("journal was not created at expanded path: %v", err)
	}
}

func TestCreateJournalUsesCurrentFolderAndName(t *testing.T) {
	root := t.TempDir()
	t.Setenv("JOURNAL_CONFIG_DIR", filepath.Join(root, "config"))
	work := filepath.Join(root, "work")
	if err := os.MkdirAll(work, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(work)
	var output bytes.Buffer
	got, err := chooseJournalMode(bufio.NewReader(strings.NewReader("c\n\nMy Thesis\n")), &output, true)
	want := filepath.Join(work, "My Thesis")
	if err != nil || got != want {
		t.Fatalf("create with default folder = %q, %v; want %q", got, err, want)
	}
	config, err := os.ReadFile(filepath.Join(want, "config.typ"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(config), `title: "My Thesis"`) {
		t.Fatalf("journal title not set:\n%s", config)
	}
	registry, err := loadRegistry()
	if err != nil || len(registry.Journals) != 1 || registry.Journals[0].Name != "My Thesis" {
		t.Fatalf("registry = %+v, %v", registry, err)
	}
}

func TestCreateJournalRejectsPathInName(t *testing.T) {
	root := t.TempDir()
	t.Setenv("JOURNAL_CONFIG_DIR", filepath.Join(root, "config"))
	var output bytes.Buffer
	got, err := chooseJournalMode(bufio.NewReader(strings.NewReader("c\n"+root+"\nbad/name\nGood Name\n")), &output, true)
	want := filepath.Join(root, "Good Name")
	if err != nil || got != want {
		t.Fatalf("create after invalid name = %q, %v; want %q", got, err, want)
	}
}

func TestChooserReconnectPromptExpandsHomePath(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "home")
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatal(err)
	}
	setTestHome(t, home)
	t.Setenv("JOURNAL_CONFIG_DIR", filepath.Join(root, "config"))
	old, err := initProject(filepath.Join(root, "old"))
	if err != nil {
		t.Fatal(err)
	}
	if err := rememberProject(old); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(old, filepath.Join(home, "Moved")); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	want := filepath.Join(home, "Moved")
	got, err := chooseJournal(bufio.NewReader(strings.NewReader("r\n~/Moved\n")), &output)
	if err != nil || got != want {
		t.Fatalf("reconnect from home path = %q, %v; want %q", got, err, want)
	}
}

func TestChooserFormattingWorksWithoutColor(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	if terminalColor(os.Stdout) {
		t.Fatal("NO_COLOR must disable terminal colors")
	}
	if got := styled("Journal", "1;36", false); got != "Journal" {
		t.Fatalf("plain output = %q", got)
	}
	if got := styled("Journal", "1;36", true); !strings.Contains(got, "\x1b[0m") {
		t.Fatalf("highlight not reset: %q", got)
	}
}

func TestKeyboardJournalSelection(t *testing.T) {
	items := []journalRecord{{Name: "First", Path: "/first"}, {Name: "Second", Path: "/second"}}
	var output bytes.Buffer
	got, err := interactiveChoice(bufio.NewReader(strings.NewReader("\x1b[B\r")), &output, items, false)
	if err != nil || got != "2" {
		t.Fatalf("arrow selection = %q, %v", got, err)
	}
	if !strings.Contains(output.String(), "Second") {
		t.Fatalf("selection was not shown: %q", output.String())
	}
	got, err = interactiveChoice(bufio.NewReader(strings.NewReader("\x03")), &output, items, false)
	if err != nil || got != "q" {
		t.Fatalf("control-C = %q, %v", got, err)
	}
	got, err = interactiveChoice(bufio.NewReader(strings.NewReader("\x1bq")), &output, items, false)
	if err != nil || got != "q" {
		t.Fatalf("escape followed by q = %q, %v", got, err)
	}
}

func TestHomeChoiceOffersEntryAndManagement(t *testing.T) {
	for input, want := range map[string]string{"\r": "new", "n": "new", "m": "manage", "c": "create", "a": "connect", "o": "open", "e": "editor", "h": "help", "q": "quit", "\x03": "quit"} {
		got, err := readHomeChoice(bufio.NewReader(strings.NewReader(input)))
		if err != nil || got != want {
			t.Errorf("home %q = %q, %v; want %q", input, got, err, want)
		}
	}
}

func TestFirstEditorChoiceIsExplicitAndSaved(t *testing.T) {
	t.Setenv("JOURNAL_CONFIG_DIR", filepath.Join(t.TempDir(), "config"))
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	command := `"` + executable + `"`
	t.Setenv("VISUAL", command)
	var output bytes.Buffer
	got, err := chooseEditor(bufio.NewReader(strings.NewReader("2\n")), &output, "")
	if err != nil || got != command {
		t.Fatalf("choice = %q, %v", got, err)
	}
	if !strings.Contains(output.String(), "Choose an editor") {
		t.Fatalf("choice was not shown: %q", output.String())
	}
	if saved, err := preferredEditor(""); err != nil || saved != got {
		t.Fatalf("saved = %q, %v", saved, err)
	}
}

func TestFirstEditorChoiceCanBeSkipped(t *testing.T) {
	t.Setenv("JOURNAL_CONFIG_DIR", filepath.Join(t.TempDir(), "config"))
	var output bytes.Buffer
	_, err := chooseEditor(bufio.NewReader(strings.NewReader("s\n")), &output, "")
	if !errors.Is(err, errCancelled) {
		t.Fatalf("skip = %v", err)
	}
	if saved, err := preferredEditor(""); err != nil || saved != "" {
		t.Fatalf("unexpected saved editor %q: %v", saved, err)
	}
}

func TestMissingEditorCanBeSkipped(t *testing.T) {
	t.Setenv("JOURNAL_CONFIG_DIR", filepath.Join(t.TempDir(), "config"))
	var output bytes.Buffer
	_, err := chooseEditor(bufio.NewReader(strings.NewReader("3\nsatz-editor-that-does-not-exist\ns\n")), &output, "")
	if !errors.Is(err, errCancelled) || !strings.Contains(output.String(), "Cannot find") {
		t.Fatalf("missing editor recovery: %v, %q", err, output.String())
	}
	if saved, err := preferredEditor(""); err != nil || saved != "" {
		t.Fatalf("unexpected saved editor %q: %v", saved, err)
	}
}

func TestManagementActionTargetsHighlightedJournal(t *testing.T) {
	items := []journalRecord{{Name: "First", Path: "/first"}, {Name: "Second", Path: "/second"}}
	for _, key := range []string{"f", "r"} {
		var output bytes.Buffer
		got, err := interactiveChoice(bufio.NewReader(strings.NewReader("\x1b[B"+key)), &output, items, false)
		if err != nil || got != key+":2" {
			t.Fatalf("action %s = %q, %v", key, got, err)
		}
	}
}

func TestRemovalRequiresConfirmation(t *testing.T) {
	root := t.TempDir()
	t.Setenv("JOURNAL_CONFIG_DIR", filepath.Join(root, "config"))
	project, err := initProject(filepath.Join(root, "journal"))
	if err != nil {
		t.Fatal(err)
	}
	if err := rememberProject(project); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	_, err = chooseJournalMode(bufio.NewReader(strings.NewReader("f\nn\nq\n")), &output, true)
	if !errors.Is(err, errCancelled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
	registry, err := loadRegistry()
	if err != nil || len(registry.Journals) != 1 {
		t.Fatalf("journal removed despite decline: %+v, %v", registry, err)
	}
}

func TestPromptEOFDoesNotChooseDefaults(t *testing.T) {
	_, err := ask(bufio.NewReader(strings.NewReader("")), "")
	if !errors.Is(err, errCancelled) {
		t.Fatalf("EOF should cancel: %v", err)
	}
}

func TestPromptCancelIsExplicit(t *testing.T) {
	_, err := ask(bufio.NewReader(strings.NewReader("/cancel\n")), "")
	if !errors.Is(err, errCancelled) {
		t.Fatalf("cancel should stop the prompt: %v", err)
	}
	value, err := ask(bufio.NewReader(strings.NewReader("q\n")), "")
	if err != nil || value != "q" {
		t.Fatalf("ordinary q should remain usable as a title: %q %v", value, err)
	}
}

func TestFitLineShortensLongNames(t *testing.T) {
	if got := fitLine("abcdefgh", 5); got != "abcd…" {
		t.Fatalf("fitLine = %q", got)
	}
}

func TestJournalViewportKeepsSelectionVisible(t *testing.T) {
	for _, tt := range []struct{ selected, count, height, start, end int }{
		{0, 20, 10, 0, 2}, {6, 20, 10, 5, 7}, {19, 20, 10, 18, 20}, {0, 2, 24, 0, 2},
	} {
		start, end := journalViewport(tt.selected, tt.count, tt.height)
		if start != tt.start || end != tt.end {
			t.Errorf("viewport(%d,%d,%d) = %d,%d; want %d,%d", tt.selected, tt.count, tt.height, start, end, tt.start, tt.end)
		}
	}
}

func packageVersion(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "typst.toml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "version") {
			continue
		}
		start := strings.Index(line, `"`)
		if start < 0 {
			continue
		}
		end := strings.Index(line[start+1:], `"`)
		if end < 0 {
			continue
		}
		return line[start+1 : start+1+end]
	}
	t.Fatal("cannot read version from typst.toml")
	return ""
}

func TestBundledRuntimeMatchesPackage(t *testing.T) {
	version := packageVersion(t)
	stamp, err := os.ReadFile(filepath.Join("runtime", "VERSION.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(stamp), "Satz "+version) {
		t.Fatalf("runtime records %q; want Satz %s; run tools/journal/sync-runtime.sh", stamp, version)
	}
	root := filepath.Join("..", "..")
	err = filepath.Walk(filepath.Join("runtime"), func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if info.IsDir() {
			return nil
		}
		relative, err := filepath.Rel("runtime", path)
		if err != nil {
			return err
		}
		if relative == "VERSION.txt" {
			return nil
		}
		source, err := os.ReadFile(filepath.Join(root, relative))
		if err != nil {
			return fmt.Errorf("runtime file has no package source: %s: %w", relative, err)
		}
		bundled, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !bytes.Equal(source, bundled) {
			return fmt.Errorf("runtime file is stale: %s; run tools/journal/sync-runtime.sh", relative)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestUpdateSatzCreatesBackupAndKeepsJournalContent(t *testing.T) {
	project, err := initProject(filepath.Join(t.TempDir(), "journal"))
	if err != nil {
		t.Fatal(err)
	}
	configBefore, err := os.ReadFile(filepath.Join(project, "config.typ"))
	if err != nil {
		t.Fatal(err)
	}
	entriesBefore, err := os.ReadFile(filepath.Join(project, "journal-entries.typ"))
	if err != nil {
		t.Fatal(err)
	}
	custom := filepath.Join(project, "_satz", "local-note.txt")
	if err := os.WriteFile(custom, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	oldVersion := "Satz 0.0.0\nSource revision: old\n"
	if err := os.WriteFile(filepath.Join(project, "_satz", "VERSION.txt"), []byte(oldVersion), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := updateSatz(project, false, true); err != nil {
		t.Fatal(err)
	}
	if got, want := journalRuntimeVersion(project), bundledRuntimeVersion(); got != want {
		t.Fatalf("runtime version = %q; want %q", got, want)
	}
	backups, err := filepath.Glob(filepath.Join(project, "_satz.backup-*"))
	if err != nil || len(backups) != 1 {
		t.Fatalf("backups = %v, %v", backups, err)
	}
	if data, err := os.ReadFile(filepath.Join(backups[0], "local-note.txt")); err != nil || string(data) != "keep" {
		t.Fatalf("backup lost custom file: %q %v", data, err)
	}
	if data, err := os.ReadFile(filepath.Join(backups[0], "VERSION.txt")); err != nil || string(data) != oldVersion {
		t.Fatalf("backup version = %q, %v", data, err)
	}
	configAfter, err := os.ReadFile(filepath.Join(project, "config.typ"))
	if err != nil {
		t.Fatal(err)
	}
	entriesAfter, err := os.ReadFile(filepath.Join(project, "journal-entries.typ"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(configBefore, configAfter) || !bytes.Equal(entriesBefore, entriesAfter) {
		t.Fatal("update changed config or entry list")
	}
	if _, err := os.Stat(custom); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("old runtime file remains in the new runtime: %v", err)
	}
}

func TestUpdateSatzCheckDoesNotChangeFiles(t *testing.T) {
	project, err := initProject(filepath.Join(t.TempDir(), "journal"))
	if err != nil {
		t.Fatal(err)
	}
	oldVersion := "Satz 0.0.0\nSource revision: old\n"
	versionPath := filepath.Join(project, "_satz", "VERSION.txt")
	if err := os.WriteFile(versionPath, []byte(oldVersion), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := updateSatz(project, true, false); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(versionPath); err != nil || string(data) != oldVersion {
		t.Fatalf("check changed runtime version: %q %v", data, err)
	}
	backups, err := filepath.Glob(filepath.Join(project, "_satz.backup-*"))
	if err != nil || len(backups) != 0 {
		t.Fatalf("check created backups: %v, %v", backups, err)
	}
}

func TestUpdateSatzIsNoOpWhenCurrent(t *testing.T) {
	project, err := initProject(filepath.Join(t.TempDir(), "journal"))
	if err != nil {
		t.Fatal(err)
	}
	versionPath := filepath.Join(project, "_satz", "VERSION.txt")
	before, err := os.ReadFile(versionPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := updateSatz(project, false, true); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(versionPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("up-to-date update changed the runtime version")
	}
	backups, err := filepath.Glob(filepath.Join(project, "_satz.backup-*"))
	if err != nil || len(backups) != 0 {
		t.Fatalf("up-to-date update created backups: %v, %v", backups, err)
	}
}

func TestUpdateSatzRejectsJournalWithoutRuntime(t *testing.T) {
	project := t.TempDir()
	if err := os.MkdirAll(filepath.Join(project, "entries"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "main.typ"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "journal-style.typ"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := updateSatz(project, false, true)
	if err == nil || !strings.Contains(err.Error(), "no bundled _satz") {
		t.Fatalf("expected missing runtime error, got %v", err)
	}
}

func TestUpdateSatzRefusesSymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation needs extra privileges on Windows")
	}
	project, err := initProject(filepath.Join(t.TempDir(), "journal"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(project, "_satz")); err != nil {
		t.Fatal(err)
	}
	target := t.TempDir()
	if err := os.Symlink(target, filepath.Join(project, "_satz")); err != nil {
		t.Skipf("cannot create symlink: %v", err)
	}
	err = updateSatz(project, false, true)
	if err == nil || !strings.Contains(err.Error(), "symlink") {
		t.Fatalf("expected symlink error, got %v", err)
	}
}

func TestUpdateSatzRejectsNonJournal(t *testing.T) {
	err := updateSatz(t.TempDir(), false, true)
	if err == nil || !strings.Contains(err.Error(), "not a journal") {
		t.Fatalf("expected not-a-journal error, got %v", err)
	}
}

func TestUpdateSatzCommandParsesFlags(t *testing.T) {
	project, err := initProject(filepath.Join(t.TempDir(), "journal"))
	if err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"update-satz", "--check", project}); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"update-satz", project, "--yes"}); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"update-satz", "--bad", project}); err == nil {
		t.Fatal("unknown flag accepted")
	}
}

func TestStarterZipDoesNotOverwriteExistingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "starter.zip")
	if err := os.WriteFile(path, []byte("important existing data"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := writeStarterZip(path); err == nil {
		t.Fatal("existing output should be preserved")
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "important existing data" {
		t.Fatalf("existing output was changed: %q %v", data, err)
	}
}

func TestShortcutPreservesExistingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "shortcut")
	if err := os.WriteFile(path, []byte("existing"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := writeShortcut(path, "/tmp/journal", "darwin"); err == nil {
		t.Fatal("existing shortcut should not be overwritten")
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "existing" {
		t.Fatalf("existing file changed: %q %v", data, err)
	}
}

func TestShortcutEscapesExecutablePaths(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "journal.command")
	if err := writeShortcut(path, "/tmp/Kyle's journal", "darwin"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(data), `'/tmp/Kyle'\''s journal'`) {
		t.Fatalf("unsafe shortcut: %q %v", data, err)
	}
}

func TestShortcutPlatformEscaping(t *testing.T) {
	root := t.TempDir()
	linux := filepath.Join(root, "journal.desktop")
	if err := writeShortcut(linux, `/tmp/50% & notes/journal`, "linux"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(linux)
	if err != nil || !strings.Contains(string(data), `Exec="/tmp/50%% & notes/journal"`) || !strings.Contains(string(data), "Terminal=true") {
		t.Fatalf("invalid Linux launcher: %q %v", data, err)
	}
	windows := filepath.Join(root, "journal.cmd")
	if err := writeShortcut(windows, `C:\50% & notes\journal.exe`, "windows"); err != nil {
		t.Fatal(err)
	}
	data, err = os.ReadFile(windows)
	if err != nil || !strings.Contains(string(data), `"C:\50%% & notes\journal.exe"`) || !strings.Contains(string(data), "DisableDelayedExpansion") {
		t.Fatalf("invalid Windows launcher: %q %v", data, err)
	}
}

func TestTypstEscapingAndKinds(t *testing.T) {
	got := typstString(`A "quote" \\ Δ`)
	if got != `"A \"quote\" \\\\ Δ"` {
		t.Fatalf("typstString() = %q", got)
	}
	for alias, want := range map[string]string{"m": "meeting", "s": "session", "n": "notes", "M": "meeting"} {
		if got := normalizeKind(alias); got != want {
			t.Errorf("normalizeKind(%q) = %q, want %q", alias, got, want)
		}
	}
	if !strings.Contains(scaffold("meeting"), "== Action Items") || strings.Contains(scaffold("meeting"), "== Goal") {
		t.Fatal("meeting scaffold is not the meeting template")
	}
	if !strings.Contains(scaffold("session"), "== Next Steps") || strings.Contains(scaffold("session"), "== Agenda") {
		t.Fatal("session scaffold is not the session template")
	}
}

func TestSplitCommandPreservesQuotedWindowsPath(t *testing.T) {
	got, err := splitCommand(`"C:\Program Files\Microsoft VS Code\bin\code.cmd" --wait`)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{`C:\Program Files\Microsoft VS Code\bin\code.cmd`, "--wait"}
	if strings.Join(got, "\x00") != strings.Join(want, "\x00") {
		t.Fatalf("splitCommand() = %#v, want %#v", got, want)
	}
}

func TestWindowsCodeUsesExeWithoutShell(t *testing.T) {
	got, ok, err := editorCommand(`C:\My Journal`, `C:\My Journal\entries\x.typ`, `"C:\Program Files\Microsoft VS Code\bin\code.cmd"`, "windows", func(string) (string, error) {
		return `C:\Program Files\Microsoft VS Code\bin\code.cmd`, nil
	}, func(path string) (os.FileInfo, error) {
		if strings.ReplaceAll(path, `\`, "/") != `C:/Program Files/Microsoft VS Code/Code.exe` {
			t.Fatalf("unexpected Code.exe path %q", path)
		}
		return fakeFileInfo{}, nil
	})
	if err != nil || !ok {
		t.Fatalf("editorCommand() = (%v, %v, %v)", got, ok, err)
	}
	wantExe := `C:/Program Files/Microsoft VS Code/Code.exe`
	if strings.ReplaceAll(got[0], `\`, "/") != wantExe {
		t.Fatalf("executable = %q, want %q", got[0], wantExe)
	}
	if got[1] != "--reuse-window" || got[2] != `C:\My Journal` || got[3] != `C:\My Journal\entries\x.typ` {
		t.Fatalf("unexpected editor args: %#v", got)
	}
	if strings.HasSuffix(strings.ToLower(got[0]), ".cmd") || strings.HasSuffix(strings.ToLower(got[0]), ".bat") {
		t.Fatal("Windows command shim must never be invoked")
	}
}

func TestEditorOpensInJournalDirectory(t *testing.T) {
	if os.PathSeparator == '\\' {
		t.Skip("shell fixture is Unix-only")
	}
	root := t.TempDir()
	project, err := initProject(filepath.Join(root, "journal"))
	if err != nil {
		t.Fatal(err)
	}
	entry, err := createEntry(project, "Editor", "notes", "", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	result := filepath.Join(root, "editor-cwd")
	t.Setenv("SATZ_TEST_EDITOR_CWD", result)
	editor := filepath.Join(root, "editor")
	if err := os.WriteFile(editor, []byte("#!/bin/sh\npwd > \"$SATZ_TEST_EDITOR_CWD\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	opened, err := openEditor(project, entry, editor)
	if err != nil || !opened {
		t.Fatalf("editor failed: %v %v", opened, err)
	}
	data, err := os.ReadFile(result)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := filepath.EvalSymlinks(strings.TrimSpace(string(data)))
	want, _ := filepath.EvalSymlinks(project)
	if got != want {
		t.Fatalf("editor working directory = %q, want %q", got, want)
	}
}

func TestEntryDatesUseTwoDigitYear(t *testing.T) {
	project, err := initProject(filepath.Join(t.TempDir(), "journal"))
	if err != nil {
		t.Fatal(err)
	}
	date := time.Date(2026, time.November, 10, 12, 0, 0, 0, time.Local)
	path, err := createEntry(project, "Date format", "notes", "", date)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "#show: journal-entry.with(") || strings.Contains(string(data), "#journal-entry(") {
		t.Fatalf("entry must use a journal-entry show rule: %s", data)
	}
	if !strings.Contains(string(data), `date: "Tuesday, 10/11/26"`) {
		t.Fatalf("unexpected entry date: %s", data)
	}
	if filepath.Base(path) != "2026-11-10-date-format.typ" {
		t.Fatalf("unexpected filename: %s", path)
	}

	entries, err := os.ReadDir(filepath.Join(project, "entries"))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), "-getting-started.typ") {
			starter, err := os.ReadFile(filepath.Join(project, "entries", entry.Name()))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(starter), "#show: journal-entry.with(") || strings.Contains(string(starter), "#journal-entry(") {
				t.Fatalf("starter must use a journal-entry show rule: %s", starter)
			}
			for _, day := range []time.Time{time.Now(), time.Now().AddDate(0, 0, -1)} {
				if strings.Contains(string(starter), `date: "`+day.Format("Monday, 02/01/06")+`"`) {
					return
				}
			}
			t.Fatalf("unexpected starter date: %s", starter)
		}
	}
	t.Fatal("starter entry missing")
}

func TestCreateEntryIsSafeAndUpdatesIncludes(t *testing.T) {
	project := t.TempDir()
	if _, err := initProject(filepath.Join(project, "My Journal")); err != nil {
		t.Fatal(err)
	}
	project = filepath.Join(project, "My Journal")
	mainBefore, err := os.ReadFile(filepath.Join(project, "main.typ"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := createEntry(project, "  ", "meeting", "", time.Now()); err == nil {
		t.Fatal("empty title should fail")
	}
	if _, err := createEntry(project, "Title", "invalid", "", time.Now()); err == nil {
		t.Fatal("invalid kind should fail")
	}
	mainAfter, _ := os.ReadFile(filepath.Join(project, "main.typ"))
	if string(mainBefore) != string(mainAfter) {
		t.Fatal("invalid input modified the journal")
	}
	date := time.Date(2026, 10, 21, 0, 0, 0, 0, time.UTC)
	title := `Quoted "title" \\ Δ`
	entry, err := createEntry(project, title, "meeting", "alpha, β", date)
	if err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{`title: "Quoted \"title\" \\\\ Δ"`, `keywords: "alpha, β"`, "== Agenda", "== What we talked about", "== Action Items"} {
		if !strings.Contains(string(content), text) {
			t.Errorf("entry does not contain %q", text)
		}
	}
	mainAfter, err = os.ReadFile(filepath.Join(project, "main.typ"))
	if err != nil {
		t.Fatal(err)
	}
	entryList, err := os.ReadFile(filepath.Join(project, "journal-entries.typ"))
	if err != nil || !strings.Contains(string(entryList), `#include "entries/2026-10-21-quoted-title-δ.typ"`) {
		t.Fatalf("entry list missing generated include: %s (%v)", entryList, err)
	}
	duplicate, err := createEntry(project, title, "meeting", "", date)
	if err != nil || duplicate == entry || !strings.HasSuffix(duplicate, "-2.typ") {
		t.Fatalf("duplicate entry not given a distinct filename: %q %v", duplicate, err)
	}
	contentAfter, _ := os.ReadFile(entry)
	if string(content) != string(contentAfter) {
		t.Fatal("duplicate entry changed the original")
	}
}

func TestMissingEntryListLinkLeavesJournalUntouched(t *testing.T) {
	project, err := initProject(filepath.Join(t.TempDir(), "journal"))
	if err != nil {
		t.Fatal(err)
	}
	mainPath := filepath.Join(project, "main.typ")
	main, err := os.ReadFile(mainPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(mainPath, []byte(strings.Replace(string(main), `#include "journal-entries.typ"`, "", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	listPath := filepath.Join(project, "journal-entries.typ")
	before, err := os.ReadFile(listPath)
	if err != nil {
		t.Fatal(err)
	}
	_, err = createEntry(project, "Disconnected", "notes", "", time.Now())
	if err == nil || !strings.Contains(err.Error(), "journal-entries.typ") {
		t.Fatalf("expected actionable missing link error, got %v", err)
	}
	after, _ := os.ReadFile(listPath)
	if string(before) != string(after) {
		t.Fatal("entry list changed")
	}
	entries, _ := os.ReadDir(filepath.Join(project, "entries"))
	if len(entries) != 1 {
		t.Fatalf("entry unexpectedly created: %v", entries)
	}
}

func TestRegistrationRequiresRealMarkerAndStyle(t *testing.T) {
	project, err := initProject(filepath.Join(t.TempDir(), "journal"))
	if err != nil {
		t.Fatal(err)
	}
	list := filepath.Join(project, "journal-entries.typ")
	data, err := os.ReadFile(list)
	if err != nil {
		t.Fatal(err)
	}
	// A substring inside another comment is not a usable marker.
	broken := strings.Replace(string(data), entriesMarker, "// example: "+entriesMarker, 1)
	if err := os.WriteFile(list, []byte(broken), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := createEntry(project, "Not registered", "notes", "", time.Now()); err == nil {
		t.Fatal("commented marker accepted")
	}
	if err := os.WriteFile(list, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(project, "journal-style.typ")); err != nil {
		t.Fatal(err)
	}
	if _, err := createEntry(project, "No style", "notes", "", time.Now()); err == nil || !strings.Contains(err.Error(), "journal-style.typ") {
		t.Fatalf("missing style not diagnosed: %v", err)
	}
}

func TestMissingEntryListReportsRecovery(t *testing.T) {
	project, err := initProject(filepath.Join(t.TempDir(), "journal"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(project, "journal-entries.typ")); err != nil {
		t.Fatal(err)
	}
	_, err = createEntry(project, "Not saved", "notes", "", time.Now())
	if err == nil || !strings.Contains(err.Error(), "journal-entries.typ") {
		t.Fatalf("missing entry list not diagnosed: %v", err)
	}
}

func TestEntryListKeepsPermissions(t *testing.T) {
	project, err := initProject(filepath.Join(t.TempDir(), "journal"))
	if err != nil {
		t.Fatal(err)
	}
	list := filepath.Join(project, "journal-entries.typ")
	if err := os.Chmod(list, 0o600); err != nil {
		t.Fatal(err)
	}
	before, err := os.Stat(list)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := createEntry(project, "Private", "notes", "", time.Now()); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(list)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != before.Mode().Perm() {
		t.Fatalf("entry list permissions changed: %o -> %o", before.Mode().Perm(), info.Mode().Perm())
	}
}

func TestEntryListSymlinkIsNotReplaced(t *testing.T) {
	project, err := initProject(filepath.Join(t.TempDir(), "journal"))
	if err != nil {
		t.Fatal(err)
	}
	list := filepath.Join(project, "journal-entries.typ")
	backing := filepath.Join(project, "my-entry-list.typ")
	if err := os.Rename(list, backing); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(backing, list); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	if _, err := createEntry(project, "Linked", "notes", "", time.Now()); err == nil {
		t.Fatal("symlinked entry list should be rejected rather than replaced")
	}
	if info, err := os.Lstat(list); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("symlink changed: %v, %v", info, err)
	}
}

func TestFailedEntryCleanupReportsAnyLeftover(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "keep"), []byte("data"), 0o600); err != nil {
		t.Fatal(err)
	}
	err := cleanupFailedEntry(dir, errors.New("registration failed"))
	if err == nil || !strings.Contains(err.Error(), "registration failed") || !strings.Contains(err.Error(), dir) {
		t.Fatalf("leftover not reported: %v", err)
	}
}

func TestEntryRegistrationFailureRemovesNewFile(t *testing.T) {
	if os.PathSeparator == '\\' || os.Geteuid() == 0 {
		t.Skip("Unix directory permissions required")
	}
	project, err := initProject(filepath.Join(t.TempDir(), "journal"))
	if err != nil {
		t.Fatal(err)
	}
	listPath := filepath.Join(project, "journal-entries.typ")
	before, err := os.ReadFile(listPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, ".satz-journal.lock"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(project, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(project, 0o755) })
	_, err = createEntry(project, "Write failure", "notes", "", time.Now())
	if err == nil {
		t.Fatal("registration should fail when its directory cannot be written")
	}
	after, err := os.ReadFile(listPath)
	if err != nil || string(after) != string(before) {
		t.Fatalf("entry list changed: %v", err)
	}
	entries, err := os.ReadDir(filepath.Join(project, "entries"))
	if err != nil || len(entries) != 1 {
		t.Fatalf("failed entry was not removed: %v, %v", entries, err)
	}
}

func TestConcurrentEntriesAllAppearInJournal(t *testing.T) {
	project, err := initProject(filepath.Join(t.TempDir(), "journal"))
	if err != nil {
		t.Fatal(err)
	}
	const count = 40
	var wg sync.WaitGroup
	errorsFound := make(chan error, count)
	for i := 0; i < count; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := createEntry(project, "Concurrent", "notes", "", time.Now())
			if err != nil {
				errorsFound <- err
			}
		}()
	}
	wg.Wait()
	close(errorsFound)
	for err := range errorsFound {
		t.Errorf("entry creation failed: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(project, "journal-entries.typ"))
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(string(data), "#include \"entries/"); got != count+1 {
		t.Fatalf("entry list has %d includes; want %d", got, count+1)
	}
}

func TestConcurrentProcessesKeepAllEntries(t *testing.T) {
	if project := os.Getenv("SATZ_TEST_CONCURRENT_PROJECT"); project != "" {
		if _, err := createEntry(project, "Process", "notes", "", time.Now()); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	project, err := initProject(filepath.Join(t.TempDir(), "journal"))
	if err != nil {
		t.Fatal(err)
	}
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	const count = 8
	commands := make([]*exec.Cmd, 0, count)
	for i := 0; i < count; i++ {
		cmd := exec.Command(executable, "-test.run=^TestConcurrentProcessesKeepAllEntries$")
		cmd.Env = append(os.Environ(), "SATZ_TEST_CONCURRENT_PROJECT="+project)
		cmd.Stderr = os.Stderr
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		commands = append(commands, cmd)
	}
	for _, cmd := range commands {
		if err := cmd.Wait(); err != nil {
			t.Errorf("child process: %v", err)
		}
	}
	data, err := os.ReadFile(filepath.Join(project, "journal-entries.typ"))
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(string(data), "#include \"entries/"); got != count+1 {
		t.Fatalf("entry list has %d includes; want %d", got, count+1)
	}
}

func TestEditableEntryTemplates(t *testing.T) {
	if _, err := exec.LookPath("typst"); err != nil {
		t.Skip("custom template validation requires the Typst CLI")
	}
	project, err := initProject(filepath.Join(t.TempDir(), "journal"))
	if err != nil {
		t.Fatal(err)
	}
	template := filepath.Join(project, "templates", "meeting.typ")
	if err := os.WriteFile(template, []byte("  == My meeting notes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	entry, err := createEntry(project, "Custom", "meeting", "", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(entry)
	if err != nil || !strings.Contains(string(content), "== My meeting notes") {
		t.Fatalf("custom template not used: %s (%v)", content, err)
	}
	if err := os.Remove(template); err != nil {
		t.Fatal(err)
	}
	if _, err := createEntry(project, "Missing", "meeting", "", time.Now()); err == nil {
		t.Fatal("missing template should fail")
	}
	if _, err := os.Stat(filepath.Join(project, "entries", time.Now().Format("2006-01-02")+"-missing.typ")); !os.IsNotExist(err) {
		t.Fatalf("failed creation left an entry: %v", err)
	}
}

func TestAllCustomizedEntryTypesCompile(t *testing.T) {
	typst, err := exec.LookPath("typst")
	if err != nil {
		t.Skip("Typst is not installed")
	}
	root := t.TempDir()
	project, err := initProject(filepath.Join(root, "journal"))
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"meeting", "session", "notes"} {
		body := "== Custom " + kind + "\nMy own structure.\n"
		if err := os.WriteFile(filepath.Join(project, "templates", kind+".typ"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		entry, err := createEntry(project, kind+" custom", kind, "custom", time.Now())
		if err != nil {
			t.Fatalf("%s: %v", kind, err)
		}
		data, err := os.ReadFile(entry)
		if err != nil || !strings.Contains(string(data), body) {
			t.Fatalf("%s template missing from entry: %v", kind, err)
		}
	}
	cmd := exec.Command(typst, "compile", "--root", project, filepath.Join(project, "main.typ"), filepath.Join(root, "journal.pdf"))
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("customized journal failed to compile: %v\n%s", err, output)
	}
}

func TestBrokenTemplateDoesNotCreateEntry(t *testing.T) {
	if _, err := exec.LookPath("typst"); err != nil {
		t.Skip("Typst is not installed")
	}
	project, err := initProject(filepath.Join(t.TempDir(), "journal"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "templates", "meeting.typ"), []byte("== Broken\n#let x = (\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	list := filepath.Join(project, "journal-entries.typ")
	before, err := os.ReadFile(list)
	if err != nil {
		t.Fatal(err)
	}
	_, err = createEntry(project, "Broken", "meeting", "", time.Now())
	if err == nil || !strings.Contains(err.Error(), "template") {
		t.Fatalf("invalid template accepted: %v", err)
	}
	after, _ := os.ReadFile(list)
	if string(before) != string(after) {
		t.Fatal("entry list changed")
	}
	entries, err := os.ReadDir(filepath.Join(project, "entries"))
	if err != nil || len(entries) != 1 {
		t.Fatalf("unexpected files after failure: %v, %v", entries, err)
	}
}

func TestCustomizedTemplateCanReferenceAnotherEntry(t *testing.T) {
	typst, err := exec.LookPath("typst")
	if err != nil {
		t.Skip("Typst is not installed")
	}
	root := t.TempDir()
	project, err := initProject(filepath.Join(root, "journal"))
	if err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(filepath.Join(project, "entries"))
	if err != nil {
		t.Fatal(err)
	}
	first := filepath.Join(project, "entries", entries[0].Name())
	file, err := os.OpenFile(first, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.WriteString("\n#figure(rect(width: 2cm, height: 1cm), caption: [Previous finding]) <previous-finding>\n"); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "templates", "meeting.typ"), []byte("== Background\nSee @previous-finding.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := createEntry(project, "Follow-up", "meeting", "", time.Now()); err != nil {
		t.Fatalf("valid cross-entry reference rejected: %v", err)
	}
	cmd := exec.Command(typst, "compile", "--root", project, filepath.Join(project, "main.typ"), filepath.Join(root, "journal.pdf"))
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("journal failed to compile: %v\n%s", err, output)
	}
}

func TestCustomizedTemplateMissingReferenceDoesNotCreateEntry(t *testing.T) {
	if _, err := exec.LookPath("typst"); err != nil {
		t.Skip("Typst is not installed")
	}
	project, err := initProject(filepath.Join(t.TempDir(), "journal"))
	if err != nil {
		t.Fatal(err)
	}
	listPath := filepath.Join(project, "journal-entries.typ")
	before, err := os.ReadFile(listPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "templates", "session.typ"), []byte("See @missing-reference.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := createEntry(project, "Missing", "session", "", time.Now()); err == nil || !strings.Contains(err.Error(), "missing-reference") {
		t.Fatalf("missing reference accepted: %v", err)
	}
	after, err := os.ReadFile(listPath)
	if err != nil || string(after) != string(before) {
		t.Fatalf("entry list changed: %v", err)
	}
	files, err := os.ReadDir(filepath.Join(project, "entries"))
	if err != nil || len(files) != 1 {
		t.Fatalf("temporary entry not cleaned up: %v, %v", files, err)
	}
	wrappers, err := filepath.Glob(filepath.Join(project, ".satz-journal-check-*.typ"))
	if err != nil || len(wrappers) != 0 {
		t.Fatalf("temporary journal not cleaned up: %v, %v", wrappers, err)
	}
}

func TestCustomizedTemplateNeedsCompilerButDefaultsDoNot(t *testing.T) {
	project, err := initProject(filepath.Join(t.TempDir(), "journal"))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", t.TempDir())
	if _, err := createEntry(project, "Default", "notes", "", time.Now()); err != nil {
		t.Fatalf("default template needs no compiler: %v", err)
	}
	if err := os.WriteFile(filepath.Join(project, "templates", "notes.typ"), []byte("== Custom\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := createEntry(project, "Custom", "notes", "", time.Now()); err == nil || !strings.Contains(err.Error(), "Typst") {
		t.Fatalf("missing compiler not diagnosed: %v", err)
	}
}

func TestLoadProjectPrefersCurrentJournalToRemembered(t *testing.T) {
	root := t.TempDir()
	remembered := filepath.Join(root, "remembered")
	current := filepath.Join(root, "current")
	for _, project := range []string{remembered, current} {
		if _, err := initProject(project); err != nil {
			t.Fatal(err)
		}
	}
	config := filepath.Join(root, "isolated-config")
	t.Setenv("JOURNAL_CONFIG_DIR", config)
	if err := rememberProject(remembered); err != nil {
		t.Fatal(err)
	}
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(current); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(old) })
	got, err := loadProject("")
	if err != nil {
		t.Fatal(err)
	}
	gotResolved, _ := filepath.EvalSymlinks(got)
	currentResolved, _ := filepath.EvalSymlinks(current)
	if gotResolved != currentResolved {
		t.Fatalf("loadProject() = %q, want current project %q", got, current)
	}
}

func TestRegistryMigratesAndKeepsMultipleJournals(t *testing.T) {
	root := t.TempDir()
	t.Setenv("JOURNAL_CONFIG_DIR", filepath.Join(root, "config"))
	first, err := initProject(filepath.Join(root, "First"))
	if err != nil {
		t.Fatal(err)
	}
	second, err := initProject(filepath.Join(root, "Second"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(configDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(configDir(), "project.json"), []byte(`{"path":`+typstString(first)+`}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := rememberProject(second); err != nil {
		t.Fatal(err)
	}
	registry, err := loadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	if len(registry.Journals) != 2 || registry.Journals[0].Path != second || registry.Journals[1].Path != first {
		t.Fatalf("unexpected migrated registry: %+v", registry)
	}
	if err := rememberProject(first); err != nil {
		t.Fatal(err)
	}
	registry, err = loadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	if len(registry.Journals) != 2 || registry.Journals[0].Path != first {
		t.Fatalf("selection duplicated or lost a journal: %+v", registry)
	}
}

func TestConcurrentJournalRegistrationsAreNotLost(t *testing.T) {
	root := t.TempDir()
	t.Setenv("JOURNAL_CONFIG_DIR", filepath.Join(root, "config"))
	const count = 25
	var wg sync.WaitGroup
	errorsFound := make(chan error, count)
	for i := 0; i < count; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if err := rememberProject(filepath.Join(root, fmt.Sprintf("journal-%d", i))); err != nil {
				errorsFound <- err
			}
		}(i)
	}
	wg.Wait()
	close(errorsFound)
	for err := range errorsFound {
		t.Errorf("registration failed: %v", err)
	}
	registry, err := loadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	if len(registry.Journals) != count {
		t.Fatalf("registry has %d journals, want %d", len(registry.Journals), count)
	}
}

func TestReconnectMovedJournalPreservesOtherRegistrations(t *testing.T) {
	root := t.TempDir()
	t.Setenv("JOURNAL_CONFIG_DIR", filepath.Join(root, "config"))
	first, err := initProject(filepath.Join(root, "First"))
	if err != nil {
		t.Fatal(err)
	}
	second, err := initProject(filepath.Join(root, "Second"))
	if err != nil {
		t.Fatal(err)
	}
	if err := rememberProject(first); err != nil {
		t.Fatal(err)
	}
	if err := rememberProject(second); err != nil {
		t.Fatal(err)
	}
	moved := filepath.Join(root, "Moved")
	if err := os.Rename(first, moved); err != nil {
		t.Fatal(err)
	}
	if err := reconnectProject(first, moved); err != nil {
		t.Fatal(err)
	}
	registry, err := loadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	if len(registry.Journals) != 2 || registry.Journals[0].Path != moved || registry.Journals[1].Path != second {
		t.Fatalf("unexpected registry: %+v", registry)
	}
	if err := reconnectProject(second, moved); err == nil {
		t.Fatal("reconnecting to an already registered journal must fail")
	}
}

func TestForgetJournalKeepsFilesAndOtherRegistrations(t *testing.T) {
	root := t.TempDir()
	t.Setenv("JOURNAL_CONFIG_DIR", filepath.Join(root, "config"))
	first, err := initProject(filepath.Join(root, "First"))
	if err != nil {
		t.Fatal(err)
	}
	second, err := initProject(filepath.Join(root, "Second"))
	if err != nil {
		t.Fatal(err)
	}
	if err := rememberProject(first); err != nil {
		t.Fatal(err)
	}
	if err := rememberProject(second); err != nil {
		t.Fatal(err)
	}
	if err := forgetProject(first); err != nil {
		t.Fatal(err)
	}
	registry, err := loadRegistry()
	if err != nil || len(registry.Journals) != 1 || registry.Journals[0].Path != second {
		t.Fatalf("unexpected registry: %+v %v", registry, err)
	}
	if _, err := os.Stat(filepath.Join(first, "main.typ")); err != nil {
		t.Fatalf("journal content removed: %v", err)
	}
}

func TestRenameJournalChangesOnlyDisplayName(t *testing.T) {
	root := t.TempDir()
	t.Setenv("JOURNAL_CONFIG_DIR", filepath.Join(root, "config"))
	project, err := initProject(filepath.Join(root, "journal"))
	if err != nil {
		t.Fatal(err)
	}
	if err := rememberProject(project); err != nil {
		t.Fatal(err)
	}
	if err := renameProject(project, "Thesis notes"); err != nil {
		t.Fatal(err)
	}
	registry, err := loadRegistry()
	if err != nil || len(registry.Journals) != 1 || registry.Journals[0].Name != "Thesis notes" || registry.Journals[0].Path != project {
		t.Fatalf("unexpected registry: %+v %v", registry, err)
	}
	if err := rememberProject(project); err != nil {
		t.Fatal(err)
	}
	registry, err = loadRegistry()
	if err != nil || registry.Journals[0].Name != "Thesis notes" {
		t.Fatalf("name not preserved: %+v %v", registry, err)
	}
	if _, err := os.Stat(filepath.Join(project, "main.typ")); err != nil {
		t.Fatalf("journal moved: %v", err)
	}
}

func TestManageSingleJournalOffersCreate(t *testing.T) {
	root := t.TempDir()
	t.Setenv("JOURNAL_CONFIG_DIR", filepath.Join(root, "config"))
	first, err := initProject(filepath.Join(root, "First"))
	if err != nil {
		t.Fatal(err)
	}
	if err := rememberProject(first); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	second := filepath.Join(root, "Second")
	got, err := chooseJournalMode(bufio.NewReader(strings.NewReader("c\n"+root+"\nSecond\n")), &output, true)
	if err != nil || got != second {
		t.Fatalf("create from management = %q, %v", got, err)
	}
}

func TestCancelNestedJournalPromptDoesNotCreateFolder(t *testing.T) {
	root := t.TempDir()
	t.Setenv("JOURNAL_CONFIG_DIR", filepath.Join(root, "config"))
	project, err := initProject(filepath.Join(root, "journal"))
	if err != nil {
		t.Fatal(err)
	}
	if err := rememberProject(project); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	_, err = chooseJournalMode(bufio.NewReader(strings.NewReader("c\n/cancel\n")), &output, true)
	if !errors.Is(err, errCancelled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
	registry, err := loadRegistry()
	if err != nil || len(registry.Journals) != 1 || registry.Journals[0].Path != project {
		t.Fatalf("registry changed: %+v %v", registry, err)
	}
}

func TestConnectRejectsIncompleteJournal(t *testing.T) {
	root := t.TempDir()
	t.Setenv("JOURNAL_CONFIG_DIR", filepath.Join(root, "config"))
	if err := os.Mkdir(filepath.Join(root, "entries"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "main.typ"), []byte("Hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"use", root}); err == nil || !strings.Contains(err.Error(), "journal-style.typ") {
		t.Fatalf("incomplete journal accepted: %v", err)
	}
	registry, err := loadRegistry()
	if err != nil || len(registry.Journals) != 0 {
		t.Fatalf("registry changed: %+v %v", registry, err)
	}
}

func TestExistingJournalStyleNeedsNoSetupFile(t *testing.T) {
	root := t.TempDir()
	project := filepath.Join(root, "journal")
	if err := os.MkdirAll(filepath.Join(project, "entries"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "journal-style.typ"), []byte("#let journal-entry(body, ..args) = body\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "main.typ"), []byte("// --- entries ---\n// --- end entries ---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	entry, err := createEntry(project, "My entry", "notes", "", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	contents, err := os.ReadFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(contents), `#import "../journal-style.typ": journal-entry`) {
		t.Fatalf("wrong entry import: %s", contents)
	}
	if _, err := os.Stat(filepath.Join(project, "setup.typ")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected setup file: %v", err)
	}
}

func TestCheckJournalReportsMissingTemplatesWithoutChangingFiles(t *testing.T) {
	project, err := initProject(filepath.Join(t.TempDir(), "journal"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(project, "templates", "meeting.typ")); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(filepath.Join(project, "journal-entries.typ"))
	if err != nil {
		t.Fatal(err)
	}
	issues := checkJournal(project)
	if len(issues) == 0 || !strings.Contains(strings.Join(issues, " "), "meeting.typ") {
		t.Fatalf("missing template not reported: %v", issues)
	}
	after, err := os.ReadFile(filepath.Join(project, "journal-entries.typ"))
	if err != nil || string(before) != string(after) {
		t.Fatal("check changed entry list")
	}
}

func TestCheckJournalReportsMissingIncludedEntry(t *testing.T) {
	project, err := initProject(filepath.Join(t.TempDir(), "journal"))
	if err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(filepath.Join(project, "entries"))
	if err != nil {
		t.Fatal(err)
	}
	name := entries[0].Name()
	if err := os.Remove(filepath.Join(project, "entries", name)); err != nil {
		t.Fatal(err)
	}
	issues := checkJournal(project)
	if !strings.Contains(strings.Join(issues, "\n"), name) {
		t.Fatalf("missing included entry not reported: %v", issues)
	}
}

type fakeFileInfo struct{}

func (fakeFileInfo) Name() string       { return "Code.exe" }
func (fakeFileInfo) Size() int64        { return 1 }
func (fakeFileInfo) Mode() os.FileMode  { return 0o755 }
func (fakeFileInfo) ModTime() time.Time { return time.Time{} }
func (fakeFileInfo) IsDir() bool        { return false }
func (fakeFileInfo) Sys() any           { return nil }

func TestGeneratedStarterAndEscapedEntryCompile(t *testing.T) {
	typst, err := exec.LookPath("typst")
	if err != nil {
		t.Skip("Typst is not installed")
	}
	parent := t.TempDir()
	project, err := initProject(filepath.Join(parent, "My Journal"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := createEntry(project, `Quoted "title" \\ Δ`, "meeting", "alpha, β", time.Now()); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(typst, "compile", "--root", project, filepath.Join(project, "main.typ"), filepath.Join(parent, "journal.pdf"))
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("typst compile failed: %v\n%s", err, output)
	}
	if info, err := os.Stat(filepath.Join(parent, "journal.pdf")); err != nil || info.Size() == 0 {
		t.Fatalf("compiled PDF missing or empty: info=%v err=%v", info, err)
	}
	configPath := filepath.Join(project, "config.typ")
	config, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	configText := strings.Replace(string(config), `theme: "neutral"`, `theme: "plum"`, 1)
	configText = strings.Replace(configText, `paper: "a4"`, `paper: "iso-b5"`, 1)
	if err := os.WriteFile(configPath, []byte(configText), 0o644); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(configText, "\n#let journal-overrides = (:)") {
		t.Fatal("starter config should leave Satz typography defaults live")
	}
	setup, err := os.ReadFile(filepath.Join(project, "journal-style.typ"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(setup), "merge((page: (paper: journal-style.paper,)), journal-overrides)") {
		t.Fatal("starter journal style should pass only paper and explicit overrides to Satz")
	}
	compileSVG := func(prefix string) {
		t.Helper()
		cmd := exec.Command(typst, "compile", "--root", project, "--format", "svg", filepath.Join(project, "main.typ"), filepath.Join(parent, prefix+"-{p}.svg"))
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("typst SVG compile failed: %v\n%s", err, output)
		}
	}
	compileSVG("before")
	coverSVG, err := os.ReadFile(filepath.Join(parent, "before-1.svg"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(coverSVG), `viewBox="0 0 498.897637795 708.661417323"`) {
		t.Fatalf("iso-b5 cover size missing from SVG: %s", coverSVG[:min(len(coverSVG), 200)])
	}
	entrySVG, err := os.ReadFile(filepath.Join(parent, "before-3.svg"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(entrySVG), "#674666") {
		t.Fatal("plum heading color is missing from generated entry")
	}
	version, err := os.ReadFile(filepath.Join(project, "_satz", "VERSION.txt"))
	wantVersion := packageVersion(t)
	if err != nil || !strings.Contains(string(version), "Satz "+wantVersion) {
		t.Fatalf("starter must record Satz %s: %q, %v", wantVersion, version, err)
	}
	defaultsPath := filepath.Join(project, "_satz", "journal", "defaults.typ")
	defaults, err := os.ReadFile(defaultsPath)
	if err != nil {
		t.Fatal(err)
	}
	changedDefaults := strings.Replace(string(defaults), "    size: 11pt,", "    size: 17pt,", 1)
	if changedDefaults == string(defaults) {
		t.Fatal("test could not locate bundled heading default")
	}
	if err := os.WriteFile(defaultsPath, []byte(changedDefaults), 0o644); err != nil {
		t.Fatal(err)
	}
	compileSVG("after")
	changedEntrySVG, err := os.ReadFile(filepath.Join(parent, "after-3.svg"))
	if err != nil {
		t.Fatal(err)
	}
	if string(entrySVG) == string(changedEntrySVG) {
		t.Fatal("changing the Satz heading default did not change the generated journal")
	}
}

func TestAllEntryTypesCompileInIndependentJournals(t *testing.T) {
	typst, err := exec.LookPath("typst")
	if err != nil {
		t.Skip("Typst is not installed")
	}
	root := t.TempDir()
	for _, name := range []string{"one", "two"} {
		project, err := initProject(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		for _, kind := range []string{"meeting", "session", "notes"} {
			if _, err := createEntry(project, kind+" example", kind, "sample", time.Now()); err != nil {
				t.Fatal(err)
			}
		}
		cmd := exec.Command(typst, "compile", "--root", project, filepath.Join(project, "main.typ"), filepath.Join(root, name+".pdf"))
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("compile %s: %v\n%s", name, err, output)
		}
	}
}

func TestExecutableJournalWorkflow(t *testing.T) {
	root := t.TempDir()
	t.Setenv("JOURNAL_CONFIG_DIR", filepath.Join(root, "config"))
	t.Setenv("VISUAL", "satz-editor-not-installed")
	t.Setenv("EDITOR", "satz-editor-not-installed")
	executable := filepath.Join(root, "journal")
	if os.PathSeparator == '\\' {
		executable += ".exe"
	}
	build := exec.Command("go", "build", "-o", executable, ".")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build executable: %v\n%s", err, output)
	}
	project := filepath.Join(root, "My Journal")
	for _, args := range [][]string{{"init", project}, {"check", project}} {
		cmd := exec.Command(executable, args...)
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, output)
		}
	}
	cmd := exec.Command(executable, "new", project)
	cmd.Stdin = strings.NewReader("Native test\nnotes\ncheck\n")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("create entry: %v\n%s", err, output)
	}
	cmd = exec.Command(executable, "search", "Native test", project)
	output, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(output), "native-test.typ") {
		t.Fatalf("search entry: %v\n%s", err, output)
	}
}

func TestJournalAcceptsRenamedMainFile(t *testing.T) {
	project := filepath.Join(t.TempDir(), "thesis-journal")
	if err := os.MkdirAll(filepath.Join(project, "entries"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "journal-style.typ"), []byte("#let journal-entry(body, ..args) = body\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	main := filepath.Join(project, "journal.typ")
	if err := os.WriteFile(main, []byte("// --- entries ---\n// --- end entries ---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !isJournal(project) {
		t.Fatal("renamed main file is not recognized as a journal")
	}
	registration, err := registrationPath(project)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(registration) != "journal.typ" {
		t.Fatalf("wrong registration file: %s", registration)
	}
	if _, err := createEntry(project, "Renamed main", "notes", "", time.Now()); err != nil {
		t.Fatal(err)
	}
	contents, err := os.ReadFile(main)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(contents), `#include "entries/`) {
		t.Fatalf("entry not added to journal.typ: %s", contents)
	}
}

func TestJournalFindsSingleTypstFileWithEndMarker(t *testing.T) {
	project := filepath.Join(t.TempDir(), "thesis-journal")
	if err := os.MkdirAll(filepath.Join(project, "entries"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "journal-style.typ"), []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "cover.typ"), []byte("= Cover\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	thesis := filepath.Join(project, "thesis.typ")
	if err := os.WriteFile(thesis, []byte("// --- entries ---\n// --- end entries ---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	registration, err := registrationPath(project)
	if err != nil {
		t.Fatal(err)
	}
	if registration != thesis {
		t.Fatalf("wrong registration file: %s", registration)
	}
	if err := os.WriteFile(filepath.Join(project, "second.typ"), []byte("// --- end entries ---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := registrationPath(project); err == nil || !strings.Contains(err.Error(), "more than one") {
		t.Fatalf("ambiguous main file not reported: %v", err)
	}
}

func TestEditorOffSkipsOpening(t *testing.T) {
	t.Setenv("JOURNAL_CONFIG_DIR", filepath.Join(t.TempDir(), "config"))
	if err := setEditorOff(); err != nil {
		t.Fatal(err)
	}
	if off, err := editorOff(); err != nil || !off {
		t.Fatalf("editorOff = %v, %v", off, err)
	}
	explicit, err := chooseEditor(bufio.NewReader(strings.NewReader("")), io.Discard, "code")
	if err != nil || explicit != "code" {
		t.Fatalf("explicit editor: %q, %v", explicit, err)
	}
	editor, err := chooseEditor(bufio.NewReader(strings.NewReader("")), io.Discard, "")
	if err != nil || editor != "" {
		t.Fatalf("chooseEditor with opening off = %q, %v", editor, err)
	}
	if err := setEditorPreference("code"); err != nil {
		t.Fatal(err)
	}
	if off, err := editorOff(); err != nil || off {
		t.Fatalf("setting an editor did not turn opening back on: %v, %v", off, err)
	}
}

func TestRenamedStarterKeepsSeparateEntryList(t *testing.T) {
	project, err := initProject(filepath.Join(t.TempDir(), "project"))
	if err != nil {
		t.Fatal(err)
	}
	main := filepath.Join(project, "Field notes.typ")
	if err := os.Rename(filepath.Join(project, "main.typ"), main); err != nil {
		t.Fatal(err)
	}
	if got, err := journalMainFile(project); err != nil || got != main {
		t.Fatalf("main: %q, %v", got, err)
	}
	list := filepath.Join(project, "journal-entries.typ")
	if got, err := registrationPath(project); err != nil || got != list {
		t.Fatalf("list: %q, %v", got, err)
	}
	if err := os.Remove(main); err != nil {
		t.Fatal(err)
	}
	if _, err := journalMainFile(project); err == nil {
		t.Fatal("orphaned list became the main file")
	}
}
