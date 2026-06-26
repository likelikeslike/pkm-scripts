package pokemon

import (
	"database/sql"
	"embed"
	"fmt"
	"sync"

	_ "modernc.org/sqlite"
	"modernc.org/sqlite/vfs"
)

//go:embed data/pokemon.db
var databaseFS embed.FS

var db *sql.DB
var dbMu sync.Mutex
var dbVFS *vfs.FS

func initDatabase() error {
	dbMu.Lock()
	defer dbMu.Unlock()

	if db != nil {
		return nil
	}

	vfsName, vfsFS, err := vfs.New(databaseFS)
	if err != nil {
		return fmt.Errorf("register embedded database filesystem: %w", err)
	}

	openedDB, err := sql.Open("sqlite", "file:data/pokemon.db?vfs="+vfsName)
	if err != nil {
		vfsFS.Close()
		return fmt.Errorf("failed to open database: %w", err)
	}

	if err := openedDB.Ping(); err != nil {
		openedDB.Close()
		vfsFS.Close()
		return fmt.Errorf("ping embedded database: %w", err)
	}

	db = openedDB
	dbVFS = vfsFS
	return nil
}
