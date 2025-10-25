package database

import (
	"database/sql"
	"encoding/json"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"beam/shared"
)

type Database struct {
	db *sql.DB
}

func New(dbPath string) (*Database, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	database := &Database{db: db}
	if err := database.createTables(); err != nil {
		return nil, err
	}

	return database, nil
}

func (d *Database) createTables() error {
	schema := `
	CREATE TABLE IF NOT EXISTS apps (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		description TEXT,
		version TEXT NOT NULL,
		type TEXT NOT NULL,
		developer TEXT,
		publisher TEXT,
		release_date DATETIME,
		updated_at DATETIME,
		created_at DATETIME,
		cover_image TEXT,
		screenshots TEXT,
		tags TEXT,
		executable TEXT,
		size INTEGER,
		featured INTEGER DEFAULT 0
	);

	CREATE INDEX IF NOT EXISTS idx_apps_type ON apps(type);
	CREATE INDEX IF NOT EXISTS idx_apps_featured ON apps(featured);
	CREATE INDEX IF NOT EXISTS idx_apps_updated_at ON apps(updated_at);
	`

	_, err := d.db.Exec(schema)
	return err
}

func (d *Database) CreateApp(app *shared.App) error {
	screenshots, _ := json.Marshal(app.Screenshots)
	tags, _ := json.Marshal(app.Tags)

	query := `
		INSERT INTO apps (id, name, description, version, type, developer, publisher,
			release_date, updated_at, created_at, cover_image, screenshots, tags,
			executable, size, featured)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := d.db.Exec(query,
		app.ID, app.Name, app.Description, app.Version, app.Type,
		app.Developer, app.Publisher, app.ReleaseDate, app.UpdatedAt,
		app.CreatedAt, app.CoverImage, screenshots, tags,
		app.Executable, app.Size, app.Featured,
	)

	return err
}

func (d *Database) UpdateApp(app *shared.App) error {
	screenshots, _ := json.Marshal(app.Screenshots)
	tags, _ := json.Marshal(app.Tags)

	query := `
		UPDATE apps SET name=?, description=?, version=?, type=?, developer=?,
			publisher=?, release_date=?, updated_at=?, cover_image=?, screenshots=?,
			tags=?, executable=?, size=?, featured=?
		WHERE id=?
	`

	_, err := d.db.Exec(query,
		app.Name, app.Description, app.Version, app.Type, app.Developer,
		app.Publisher, app.ReleaseDate, time.Now(), app.CoverImage,
		screenshots, tags, app.Executable, app.Size, app.Featured, app.ID,
	)

	return err
}

func (d *Database) GetApp(id string) (*shared.App, error) {
	query := `SELECT * FROM apps WHERE id=?`
	row := d.db.QueryRow(query, id)

	return d.scanApp(row)
}

func (d *Database) GetAllApps(filter *shared.AppFilter) ([]*shared.App, error) {
	query := `SELECT * FROM apps WHERE 1=1`
	args := []interface{}{}

	if filter.Type != "" {
		query += ` AND type=?`
		args = append(args, filter.Type)
	}

	if filter.Featured {
		query += ` AND featured=1`
	}

	if filter.Search != "" {
		query += ` AND (name LIKE ? OR description LIKE ?)`
		searchTerm := "%" + filter.Search + "%"
		args = append(args, searchTerm, searchTerm)
	}

	// Sorting
	if filter.SortBy != "" {
		sortOrder := "ASC"
		if filter.SortOrder == "desc" {
			sortOrder = "DESC"
		}
		query += ` ORDER BY ` + filter.SortBy + ` ` + sortOrder
	} else {
		query += ` ORDER BY updated_at DESC`
	}

	// Pagination
	if filter.Limit > 0 {
		query += ` LIMIT ?`
		args = append(args, filter.Limit)
		if filter.Offset > 0 {
			query += ` OFFSET ?`
			args = append(args, filter.Offset)
		}
	}

	rows, err := d.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	apps := []*shared.App{}
	for rows.Next() {
		app, err := d.scanApp(rows)
		if err != nil {
			continue
		}
		apps = append(apps, app)
	}

	return apps, nil
}

func (d *Database) DeleteApp(id string) error {
	query := `DELETE FROM apps WHERE id=?`
	_, err := d.db.Exec(query, id)
	return err
}

func (d *Database) scanApp(scanner interface {
	Scan(dest ...interface{}) error
}) (*shared.App, error) {
	var app shared.App
	var screenshots, tags string
	var featured int

	err := scanner.Scan(
		&app.ID, &app.Name, &app.Description, &app.Version, &app.Type,
		&app.Developer, &app.Publisher, &app.ReleaseDate, &app.UpdatedAt,
		&app.CreatedAt, &app.CoverImage, &screenshots, &tags,
		&app.Executable, &app.Size, &featured,
	)

	if err != nil {
		return nil, err
	}

	json.Unmarshal([]byte(screenshots), &app.Screenshots)
	json.Unmarshal([]byte(tags), &app.Tags)
	app.Featured = featured == 1

	return &app, nil
}

func (d *Database) Close() error {
	return d.db.Close()
}
