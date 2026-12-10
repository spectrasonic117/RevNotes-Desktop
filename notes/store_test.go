package notes_test

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/Revien/RevNotes-Desktop/notes"
)

func TestElectronNotesRoundTrip(t *testing.T) {
	root := t.TempDir()
	folder := filepath.Join(root, "Apuntes 📁")
	if err := os.Mkdir(folder, 0755); err != nil {
		t.Fatal(err)
	}
	const legacy = `<h1>¡Hola! 📝</h1><p><strong>RevNotes</strong></p>`
	for name, content := range map[string]string{"anterior.txt": legacy, "ignore.md": "not a note", "plana.txt": "Hola\nRevNotes"} {
		if err := os.WriteFile(filepath.Join(folder, name), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	store, err := notes.NewStore(root)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := store.ListFolders(); err != nil || !reflect.DeepEqual(got, []string{"Apuntes 📁"}) {
		t.Fatalf("folders = %v, %v", got, err)
	}
	const name = "Apuntes 📁"
	if got, err := store.ListFiles(name); err != nil || !reflect.DeepEqual(got, []string{"anterior.txt", "plana.txt"}) {
		t.Fatalf("notes = %v, %v", got, err)
	}
	for file, want := range map[string]string{"anterior.txt": legacy, "plana.txt": "Hola\nRevNotes"} {
		if got, err := store.ReadFile(name, file); err != nil || got != want {
			t.Fatalf("read = %q, %v", got, err)
		}
	}
	for _, want := range []string{"nueva nota.txt", "nueva nota1.txt"} {
		if got, err := store.CreateFile(name, "nueva nota"); err != nil || got != want {
			t.Fatalf("create = %q, %v", got, err)
		}
	}
	if err := store.SaveFile(name, "nueva nota.txt", "nueva nota1.txt", "must not replace"); err == nil {
		t.Fatal("duplicate rename succeeded")
	}
	for _, file := range []string{"nueva nota.txt", "nueva nota1.txt"} {
		if got, err := store.ReadFile(name, file); err != nil || got != "" {
			t.Fatalf("duplicate rename modified %s: %q, %v", file, got, err)
		}
	}
	const updated = `<p>Nuevo <em>formato</em></p>`
	if err := store.SaveFile(name, "nueva nota.txt", "título nuevo.txt", updated); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(filepath.Join(folder, "título nuevo.txt")); err != nil || string(got) != updated {
		t.Fatalf("on disk = %q, %v", got, err)
	}
	if _, err := os.Stat(filepath.Join(folder, "nueva nota.txt")); !os.IsNotExist(err) {
		t.Fatalf("old name still exists: %v", err)
	}
	if err := store.DeleteFile(name, "nueva nota1.txt"); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateFolder("Otra"); err != nil {
		t.Fatal(err)
	}
	if err := store.RenameFolder(name, "Otra"); err == nil {
		t.Fatal("duplicate folder rename succeeded")
	}
	if err := store.RenameFolder(name, "Renombrada"); err != nil {
		t.Fatal(err)
	}
	if got, err := store.ReadFile("Renombrada", "anterior.txt"); err != nil || got != legacy {
		t.Fatalf("existing note after folder rename = %q, %v", got, err)
	}
	if err := store.DeleteFolder("Renombrada"); err != nil {
		t.Fatal(err)
	}
	if got, err := store.ListFolders(); err != nil || !reflect.DeepEqual(got, []string{"Otra"}) {
		t.Fatalf("folders after delete = %v, %v", got, err)
	}
}

func TestNoteOperationsStayInsideSelectedFolder(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	store, err := notes.NewStore(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.CreateFolder("Notes"); err != nil {
		t.Fatal(err)
	}
	value := filepath.Join(outside, "outside.txt")
	if err := os.WriteFile(value, []byte("outside"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "linked")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(value, filepath.Join(root, "Notes", "linked.txt")); err != nil {
		t.Fatal(err)
	}
	if got, err := store.ListFolders(); err != nil || !reflect.DeepEqual(got, []string{"Notes"}) {
		t.Fatalf("listed external folder: %v, %v", got, err)
	}
	if got, err := store.ListFiles("Notes"); err != nil || len(got) != 0 {
		t.Fatalf("listed external note: %v, %v", got, err)
	}
	if _, err := store.ReadFile("linked", "outside.txt"); err == nil {
		t.Error("read through folder symlink")
	}
	if err := store.SaveFile("Notes", "linked.txt", "linked.txt", "changed"); err == nil {
		t.Error("write through note symlink")
	}
	if err := store.DeleteFolder(".."); err == nil {
		t.Error("deleted parent")
	}
	if err := store.CreateFolder("../escaped"); err == nil {
		t.Error("created escaped folder")
	}
	if got, err := os.ReadFile(value); err != nil || string(got) != "outside" {
		t.Fatalf("external note changed: %q, %v", got, err)
	}
}
