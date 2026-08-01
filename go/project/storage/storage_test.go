package storage

import (
	"os"
	"path/filepath"
	"testing"

	modellib "learn-languages/project/model"
)

func TestJSONStorageLoadSave(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "data", "tasks.json")
	store := NewJSONStorage(filename)

	tasks, err := store.Load()
	if err != nil || len(tasks) != 0 {
		t.Fatalf("Load() missing file = %+v, %v", tasks, err)
	}

	want := []modellib.TaskItem{{ID: "1", Title: "学习 Go", Priority: 1, CreatedAt: 100}}
	if err := store.Save(want); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	got, err := store.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(got) != 1 || got[0] != want[0] {
		t.Fatalf("Load() = %+v, want %+v", got, want)
	}
}

func TestJSONStorageRejectsInvalidJSON(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "tasks.json")
	if err := os.WriteFile(filename, []byte("not json"), 0644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	if _, err := NewJSONStorage(filename).Load(); err == nil {
		t.Fatal("Load() expected invalid JSON error")
	}
}
