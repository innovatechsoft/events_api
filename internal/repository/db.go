package repository

import (
	"database/sql"

	"github.com/google/uuid"
	"github.com/innovatechsoft/taller-task/internal/models"
	_ "github.com/lib/pq"
)

const (
	connStr = "postgres://user:password@localhost:5432/eventsdb?sslmode=disable"
)

func ConnectToDB() (*sql.DB, error) {
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	return db, db.Ping()
}

func createDBIfNotExists(db *sql.DB) error {
	query := `CREATE TABLE IF NOT EXISTS events (
		id UUID PRIMARY KEY,
		title VARCHAR(100),
		description TEXT,
		start_time TIMESTAMP,
		end_time TIMESTAMP,
		created_at TIMESTAMP
	);`
	_, err := db.Exec(query)
	return err
}

func InsertEvent(db *sql.DB, eve models.Event) error {
	query := `INSERT INTO events (id, title, description, start_time, end_time, created_at) VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := db.Exec(query, eve.ID, eve.Title, eve.Description, eve.StartTime, eve.EndTime, eve.CreatedAt)
	return err
}

func GetAllEvents(db *sql.DB) ([]models.Event, error) {
	query := `SELECT id, title, description, start_time, end_time, created_at FROM events`
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []models.Event
	for rows.Next() {
		var eve models.Event
		err := rows.Scan(&eve.ID, &eve.Title, &eve.Description, &eve.StartTime, &eve.EndTime, &eve.CreatedAt)
		if err != nil {
			return nil, err
		}
		events = append(events, eve)
	}
	return events, nil
}

func GetEventByID(db *sql.DB, id uuid.UUID) ([]models.Event, error) {
	query := `SELECT id, title, description, start_time, end_time, created_at FROM events`
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []models.Event
	for rows.Next() {
		var eve models.Event
		err := rows.Scan(&eve.ID, &eve.Title, &eve.Description, &eve.StartTime, &eve.EndTime, &eve.CreatedAt)
		if err != nil {
			return nil, err
		}
		events = append(events, eve)
	}
	return events, nil
}
