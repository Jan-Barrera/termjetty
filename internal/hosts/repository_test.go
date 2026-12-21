package hosts

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/Jan-Barrera/termjetty/internal/storage"
)

func TestRepositoryCRUD(t *testing.T) {
	dir := t.TempDir()
	db, err := storage.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	repo := NewRepository(db)
	ctx := context.Background()

	h, err := repo.Create(ctx, HostInput{
		Name: "prod", Address: "example.com", Port: 22, Username: "deploy",
		AuthMethod: AuthPassword, Tags: []string{"production"},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}

	list, err := repo.List(ctx, "prod")
	if err != nil || len(list) != 1 {
		t.Fatalf("list: %v %d", err, len(list))
	}
	if len(list[0].Tags) != 1 || list[0].Tags[0] != "production" {
		t.Fatalf("tags: %v", list[0].Tags)
	}

	_, err = repo.Update(ctx, h.ID, HostInput{
		Name: "prod-api", Address: "example.com", Port: 22, Username: "deploy",
		AuthMethod: AuthPassword, Favorite: true,
	}, nil, false)
	if err != nil {
		t.Fatal(err)
	}

	if err := repo.Delete(ctx, h.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "test.db")); err != nil {
		t.Fatal(err)
	}
}