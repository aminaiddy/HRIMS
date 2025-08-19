package repository

import (
	"context"
	"fmt"
	"os"
	"time"
	"training-backend/services/database"
	"training-backend/services/entity"

	"github.com/jackc/pgtype"
	"github.com/jackc/pgx/v4/pgxpool"
)

// SportsParticipantConn Initializes connection to DB
type SportsParticipantConn struct {
	conn *pgxpool.Pool
}

// NewSportsParticipant Connects to DB
func NewSportsParticipant() *SportsParticipantConn {
	conn, err := database.Connect()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", err)
	}
	return &SportsParticipantConn{conn: conn}
}

// Create Inserts new record to DB
func (con *SportsParticipantConn) Create(p *entity.SportsParticipant) (int32, error) {
	var id int32
	query := `INSERT INTO sports_participants 
		(event_id, employee_id, team_name, performance_notes, created_by, created_at) 
		VALUES($1,$2,$3,$4,$5,$6) RETURNING id`

	err := con.conn.QueryRow(context.Background(), query,
		p.EventID,
		p.EmployeeID,
		p.TeamName,
		p.PerformanceNotes,
		p.CreatedBy,
		time.Now().Local(),
	).Scan(&id)

	return id, err
}

// CheckParticipant Checks if participant exists by event and employee
func (con *SportsParticipantConn) CheckParticipant(eventID, employeeID int32) (bool, error) {
	var exists bool
	query := "SELECT EXISTS(SELECT 1 FROM sports_participants WHERE event_id=$1 AND employee_id=$2 AND deleted_at IS NULL)"
	err := con.conn.QueryRow(context.Background(), query, eventID, employeeID).Scan(&exists)
	return exists, err
}

func sportsParticipantSelectQuery() string {
	return `SELECT
				id,
				event_id,
				employee_id,
				team_name,
				performance_notes,
				created_by,
				updated_by,
				deleted_by,
				created_at,
				updated_at,
				deleted_at
			FROM sports_participants WHERE deleted_at IS NULL`
}

// List Lists all participants
func (con *SportsParticipantConn) List() ([]*entity.SportsParticipant, error) {
	var (
		id              pgtype.Int4
		eventID         pgtype.Int4
		employeeID      pgtype.Int4
		teamName        pgtype.Text
		performanceNotes pgtype.Text
		createdBy       pgtype.Int4
		updatedBy       pgtype.Int4
		deletedBy       pgtype.Int4
		createdAt       pgtype.Timestamp
		updatedAt       pgtype.Timestamp
		deletedAt       pgtype.Timestamp
	)

	var items []*entity.SportsParticipant

	rows, err := con.conn.Query(context.Background(), sportsParticipantSelectQuery())
	if err != nil {
		return []*entity.SportsParticipant{}, err
	}

	for rows.Next() {
		if err := rows.Scan(
			&id,
			&eventID,
			&employeeID,
			&teamName,
			&performanceNotes,
			&createdBy,
			&updatedBy,
			&deletedBy,
			&createdAt,
			&updatedAt,
			&deletedAt,
		); err != nil {
			return []*entity.SportsParticipant{}, err
		}

		item := &entity.SportsParticipant{
			ID:               id.Int,
			EventID:          eventID.Int,
			EmployeeID:       employeeID.Int,
			TeamName:         teamName.String,
			PerformanceNotes: performanceNotes.String,
			CreatedBy:        createdBy.Int,
			UpdatedBy:        updatedBy.Int,
			DeletedBy:        deletedBy.Int,
			CreatedAt:        createdAt.Time.Local(),
			UpdatedAt:        updatedAt.Time.Local(),
			DeletedAt:        deletedAt.Time.Local(),
		}
		items = append(items, item)
	}

	return items, nil
}

// Get Gets single participant by ID
func (con *SportsParticipantConn) Get(id int32) (*entity.SportsParticipant, error) {
	var (
		eventID         pgtype.Int4
		employeeID      pgtype.Int4
		teamName        pgtype.Text
		performanceNotes pgtype.Text
		createdBy       pgtype.Int4
		updatedBy       pgtype.Int4
		deletedBy       pgtype.Int4
		createdAt       pgtype.Timestamp
		updatedAt       pgtype.Timestamp
		deletedAt       pgtype.Timestamp
	)

	query := sportsParticipantSelectQuery() + " AND id=$1"

	err := con.conn.QueryRow(context.Background(), query, id).Scan(
		&id,
		&eventID,
		&employeeID,
		&teamName,
		&performanceNotes,
		&createdBy,
		&updatedBy,
		&deletedBy,
		&createdAt,
		&updatedAt,
		&deletedAt,
	)
	if err != nil {
		return nil, err
	}

	item := &entity.SportsParticipant{
		ID:               id,
		EventID:          eventID.Int,
		EmployeeID:       employeeID.Int,
		TeamName:         teamName.String,
		PerformanceNotes: performanceNotes.String,
		CreatedBy:        createdBy.Int,
		UpdatedBy:        updatedBy.Int,
		DeletedBy:        deletedBy.Int,
		CreatedAt:        createdAt.Time.Local(),
		UpdatedAt:        updatedAt.Time.Local(),
		DeletedAt:        deletedAt.Time.Local(),
	}

	return item, nil
}

// Update Updates single participant by ID
func (con *SportsParticipantConn) Update(p *entity.SportsParticipant) (int32, error) {
	query := `UPDATE sports_participants SET 
				team_name=$1, performance_notes=$2, updated_by=$3, updated_at=$4
			  WHERE id=$5`
	_, err := con.conn.Exec(context.Background(), query,
		p.TeamName,
		p.PerformanceNotes,
		p.UpdatedBy,
		time.Now().Local(),
		p.ID,
	)
	return p.ID, err
}

// SoftDelete Softly delete participant by ID
func (con *SportsParticipantConn) SoftDelete(id, deletedBy int32) error {
	query := "UPDATE sports_participants SET deleted_by=$1, deleted_at=$2 WHERE id=$3"
	_, err := con.conn.Exec(context.Background(), query, deletedBy, time.Now().Local(), id)
	return err
}

// HardDelete Permanently delete participant by ID
func (con *SportsParticipantConn) HardDelete(id int32) error {
	query := "DELETE FROM sports_participants WHERE id=$1"
	_, err := con.conn.Exec(context.Background(), query, id)
	return err
}
