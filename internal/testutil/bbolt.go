package testutil

import (
	"path/filepath"
	"testing"

	"github.com/nekomeowww/hyphen/internal/dao"
)

func NewBBolt(t testing.TB) *dao.BBolt {
	t.Helper()

	db, err := dao.NewBBolt(filepath.Join(t.TempDir(), "test.db"))(dao.NewBBoltParam{})
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}

	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
	})

	return db
}
