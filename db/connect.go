// Package db handles the database connection and initialization.
package db

import (
	"errors"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/AmanDhally/pomox/config"
	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

const DBFile = config.AppName + ".db"

// Connect connects to the SQLite database,
// creates the necessary directories,
// and performs migrations if needed.
func Connect() (*sqlx.DB, error) {
	dbDir, err := getDBDir()
	if err != nil {
		log.Println("failed to get db path:", err)
		return nil, err
	}

	// create the db directory if it doesn't exist
	if err = os.MkdirAll(dbDir, 0o755); err != nil {
		log.Println("failed to create db directory:", err)
		return nil, err
	}

	// migrate session history from legacy pomo path if pomox DB doesn't exist yet
	migrateFromLegacyDB(dbDir)

	dbPath := filepath.Join(dbDir, DBFile)

	db, err := sqlx.Open("sqlite", dbPath)
	if err != nil {
		log.Println("failed to connect to the db:", err)
		return nil, err
	}
	log.Println("connected to the db")

	if err = db.Ping(); err != nil {
		log.Println("failed to ping the db:", err)
		return nil, err
	}
	log.Println("pinged the db")

	// limit the number of open connections to 1
	db.SetMaxOpenConns(1)

	// migrate the database
	if err = createSchema(db); err != nil {
		log.Println("failed to migrate the db:", err)
		return nil, err
	}

	if err = migrateAddTitle(db); err != nil {
		log.Println("failed to run title migration:", err)
		return nil, err
	}

	return db, nil
}

func createSchema(db *sqlx.DB) error {
	if _, err := db.Exec(schema); err != nil {
		return err
	}
	log.Println("created the schema")

	return nil
}

// migrateAddTitle adds the title column to existing databases that predate the feature.
func migrateAddTitle(db *sqlx.DB) error {
	_, err := db.Exec("ALTER TABLE sessions ADD COLUMN title TEXT NOT NULL DEFAULT '';")
	if err != nil {
		if strings.Contains(err.Error(), "duplicate column name") {
			return nil // already migrated
		}
		return err
	}
	log.Println("migrated: added title column")
	return nil
}

// migrateFromLegacyDB copies pomo.db to pomox.db on first run after rename.
func migrateFromLegacyDB(newDir string) {
	newPath := filepath.Join(newDir, DBFile)
	if _, err := os.Stat(newPath); err == nil {
		return // new DB already exists
	}

	// locate old pomo.db
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return
	}

	var oldDir string
	if runtime.GOOS == "linux" || runtime.GOOS == "darwin" {
		oldDir = filepath.Join(homeDir, ".local", "state", "pomo")
	} else {
		cfgDir, err2 := os.UserConfigDir()
		if err2 != nil {
			return
		}
		oldDir = filepath.Join(cfgDir, "pomo")
	}

	oldPath := filepath.Join(oldDir, "pomo.db")
	if _, err := os.Stat(oldPath); err != nil {
		return // no legacy DB to migrate
	}

	if err := copyFile(oldPath, newPath); err != nil {
		log.Println("warning: could not migrate legacy DB:", err)
		return
	}

	log.Println("migrated session history from", oldPath, "to", newPath)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}

// returns the path to the db directory
func getDBDir() (string, error) {
	var dir string

	// on Linux and macOS, use ~/.local/state
	if runtime.GOOS == "linux" || runtime.GOOS == "darwin" {
		dir = os.Getenv("HOME")
		if dir == "" {
			return "", errors.New("$HOME is not defined")
		}

		dir = filepath.Join(dir, ".local", "state")
	} else {
		// on other OSes, use the standard user config directory
		var err error
		dir, err = os.UserConfigDir()
		if err != nil {
			return "", err
		}
	}

	// join the dir with the app name
	return filepath.Join(dir, config.AppName), nil
}
