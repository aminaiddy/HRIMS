package repository

import (
	"context"
	"fmt"
	"time"
	"training-backend/services/database"
	"training-backend/services/entity"

	"github.com/jackc/pgtype"
	"github.com/jackc/pgx/v4/pgxpool"
)

// SportsEventConn handles DB operations for sports events
type SportsEventConn struct {
	conn *pgxpool.Pool
}

// NewSportsEventRepo connects to the DB
func NewSportsEventRepo() (*SportsEventConn, error) {
	conn, err := database.Connect()
	if err != nil {
		return nil, fmt.Errorf("unable to connect to database: %w", err)
	}
	return &SportsEventConn{conn: conn}, nil
}

// Create adds a new sports event
func (con *SportsEventConn) Create(e *entity.SportsEvent) (int32, error) {
	var id int32
	query := `INSERT INTO sports_events
		(event_name, description, location, event_date, start_time, end_time, organized_by, created_by, created_at)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id`

	err := con.conn.QueryRow(context.Background(), query,
		e.EventName, e.Description, e.Location, e.EventDate,
		e.StartTime, e.EndTime, e.OrganizedBy, e.CreatedBy, time.Now().UTC(),
	).Scan(&id)
	return id, err
}

func sportsEventSelectQuery() string {
	return `SELECT
		id,
		event_name,
		description,
		location,
		event_date,
		start_time,
		end_time,
		organized_by,
		created_by,
		updated_by,
		deleted_by,
		created_at,
		updated_at,
		deleted_at
	FROM sports_events WHERE deleted_at IS NULL`
}

// List returns all non-deleted sports events
func (con *SportsEventConn) List() ([]*entity.SportsEvent, error) {
	var items []*entity.SportsEvent

	var id pgtype.Int4
	var eventName, description, location pgtype.Text
	var eventDate pgtype.Timestamp
	var startTime, endTime pgtype.Timestamp
	var organizedBy, createdBy, updatedBy, deletedBy pgtype.Int4
	var createdAt, updatedAt, deletedAt pgtype.Timestamp

	query := sportsEventSelectQuery()
	rows, err := con.conn.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		if err := rows.Scan(
			&id,
			&eventName,
			&description,
			&location,
			&eventDate,
			&startTime,
			&endTime,
			&organizedBy,
			&createdBy,
			&updatedBy,
			&deletedBy,
			&createdAt,
			&updatedAt,
			&deletedAt,
		); err != nil {
			return nil, err
		}

		item := &entity.SportsEvent{
			ID:          id.Int,
			EventName:   eventName.String,
			Description: description.String,
			Location:    location.String,
			EventDate:   eventDate.Time.Local(),
			StartTime:   &startTime.Time,
			EndTime:     &endTime.Time,
			OrganizedBy: organizedBy.Int,
			CreatedBy:   createdBy.Int,
			UpdatedBy:   updatedBy.Int,
			DeletedBy:   deletedBy.Int,
			CreatedAt:   createdAt.Time.Local(),
			UpdatedAt:   updatedAt.Time.Local(),
			DeletedAt:   deletedAt.Time.Local(),
		}
		items = append(items, item)
	}

	return items, nil
}

// Get retrieves a single sports event by ID
func (con *SportsEventConn) Get(id int32) (*entity.SportsEvent, error) {
	var eventName, description, location pgtype.Text
	var eventDate pgtype.Timestamp
	var startTime, endTime pgtype.Timestamp
	var organizedBy, createdBy, updatedBy, deletedBy pgtype.Int4
	var createdAt, updatedAt, deletedAt pgtype.Timestamp

	query := sportsEventSelectQuery() + " AND id = $1"
	var item *entity.SportsEvent
	err := con.conn.QueryRow(context.Background(), query, id).Scan(
		&id,
		&eventName,
		&description,
		&location,
		&eventDate,
		&startTime,
		&endTime,
		&organizedBy,
		&createdBy,
		&updatedBy,
		&deletedBy,
		&createdAt,
		&updatedAt,
		&deletedAt,
	)
	if err != nil {
		return item, err
	}

	item = &entity.SportsEvent{
		ID:          id,
		EventName:   eventName.String,
		Description: description.String,
		Location:    location.String,
		EventDate:   eventDate.Time.Local(),
		StartTime:   &startTime.Time,
		EndTime:     &endTime.Time,
		OrganizedBy: organizedBy.Int,
		CreatedBy:   createdBy.Int,
		UpdatedBy:   updatedBy.Int,
		DeletedBy:   deletedBy.Int,
		CreatedAt:   createdAt.Time.Local(),
		UpdatedAt:   updatedAt.Time.Local(),
		DeletedAt:   deletedAt.Time.Local(),
	}
	return item, nil
}

// Update modifies an existing sports event
func (con *SportsEventConn) Update(e *entity.SportsEvent) (int32, error) {
	query := `UPDATE sports_events SET
		event_name=$1,
		description=$2,
		location=$3,
		event_date=$4,
		start_time=$5,
		end_time=$6,
		organized_by=$7,
		updated_by=$8,
		updated_at=$9
		WHERE id=$10`

	_, err := con.conn.Exec(context.Background(), query,
		e.EventName, e.Description, e.Location, e.EventDate,
		e.StartTime, e.EndTime, e.OrganizedBy, e.UpdatedBy, time.Now().UTC(), e.ID,
	)
	return e.ID, err
}

// SoftDelete marks an event as deleted
func (con *SportsEventConn) SoftDelete(id, deletedBy int32) error {
	query := `UPDATE sports_events SET deleted_by=$1, deleted_at=$2 WHERE id=$3`
	_, err := con.conn.Exec(context.Background(), query, deletedBy, time.Now().UTC(), id)
	return err
}

// HardDelete permanently removes an event
func (con *SportsEventConn) HardDelete(id int32) error {
	query := `DELETE FROM sports_events WHERE id=$1`
	_, err := con.conn.Exec(context.Background(), query, id)
	return err
}
