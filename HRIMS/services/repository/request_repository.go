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

// RequestConn Initializes connection to DB
type RequestConn struct {
	conn *pgxpool.Pool
}

// NewRequestRepo Connects to DB
func NewRequestRepo() *RequestConn {
	conn, err := database.Connect()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", err)
	}
	return &RequestConn{
		conn: conn,
	}
}

// Create Inserts new record to DB
func (con *RequestConn) Create(e *entity.Request) (int32, error) {
	var id int32
	query := `INSERT INTO request 
		(officer_id, title, content, status, submitted_at, position_id, department_id, created_by, created_at) 
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id`

	err := con.conn.QueryRow(context.Background(), query,
		e.OfficerID,
		e.Title,
		e.Content,
		e.Status,
		e.SubmittedAt,
		e.PositionID,
		e.DepartmentID,
		e.CreatedBy,
		time.Now().Local(),
	).Scan(&id)

	return id, err
}

func requestSelectQuery() string {
	return `SELECT
				id,
				officer_id,
				title,
				content,
				status,
				submitted_at,
				position_id,
				department_id,
				created_by,
				updated_by,
				deleted_by,
				created_at,
				updated_at,
				deleted_at
			FROM request WHERE deleted_at IS NULL`
}

// List Lists all records
func (con *RequestConn) List() ([]*entity.Request, error) {
	var (
		id           pgtype.Int4
		officerID    pgtype.Int4
		title        pgtype.Text
		content      pgtype.Text
		status       pgtype.Text
		submittedAt  pgtype.Timestamp
		positionID   pgtype.Int4
		departmentID pgtype.Int4
		createdBy    pgtype.Int4
		updatedBy    pgtype.Int4
		deletedBy    pgtype.Int4
		createdAt    pgtype.Timestamp
		updatedAt    pgtype.Timestamp
		deletedAt    pgtype.Timestamp
	)

	var items []*entity.Request

	query := requestSelectQuery()
	rows, err := con.conn.Query(context.Background(), query)
	if err != nil {
		return []*entity.Request{}, err
	}

	for rows.Next() {
		if err := rows.Scan(
			&id,
			&officerID,
			&title,
			&content,
			&status,
			&submittedAt,
			&positionID,
			&departmentID,
			&createdBy,
			&updatedBy,
			&deletedBy,
			&createdAt,
			&updatedAt,
			&deletedAt,
		); err != nil {
			return []*entity.Request{}, err
		}

		var posID, deptID *int32
		if positionID.Status == pgtype.Present {
			posID = &positionID.Int
		}
		if departmentID.Status == pgtype.Present {
			deptID = &departmentID.Int
		}

		item := &entity.Request{
			ID:           id.Int,
			OfficerID:    officerID.Int,
			Title:        title.String,
			Content:      content.String,
			Status:       status.String,
			SubmittedAt:  submittedAt.Time.Local(),
			PositionID:   posID,
			DepartmentID: deptID,
			CreatedBy:    createdBy.Int,
			UpdatedBy:    updatedBy.Int,
			DeletedBy:    deletedBy.Int,
			CreatedAt:    createdAt.Time.Local(),
			UpdatedAt:    updatedAt.Time.Local(),
			DeletedAt:    deletedAt.Time.Local(),
		}
		items = append(items, item)
	}

	return items, err
}

// Get Gets single record by ID field
func (con *RequestConn) Get(id int32) (*entity.Request, error) {
	var (
		officerID    pgtype.Int4
		title        pgtype.Text
		content      pgtype.Text
		status       pgtype.Text
		submittedAt  pgtype.Timestamp
		positionID   pgtype.Int4
		departmentID pgtype.Int4
		createdBy    pgtype.Int4
		updatedBy    pgtype.Int4
		deletedBy    pgtype.Int4
		createdAt    pgtype.Timestamp
		updatedAt    pgtype.Timestamp
		deletedAt    pgtype.Timestamp
	)

	var item *entity.Request

	query := requestSelectQuery() + ` AND id = $1`
	err := con.conn.QueryRow(context.Background(), query, id).Scan(
		&id,
		&officerID,
		&title,
		&content,
		&status,
		&submittedAt,
		&positionID,
		&departmentID,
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

	var posID, deptID *int32
	if positionID.Status == pgtype.Present {
		posID = &positionID.Int
	}
	if departmentID.Status == pgtype.Present {
		deptID = &departmentID.Int
	}

	item = &entity.Request{
		ID:           id,
		OfficerID:    officerID.Int,
		Title:        title.String,
		Content:      content.String,
		Status:       status.String,
		SubmittedAt:  submittedAt.Time.Local(),
		PositionID:   posID,
		DepartmentID: deptID,
		CreatedBy:    createdBy.Int,
		UpdatedBy:    updatedBy.Int,
		DeletedBy:    deletedBy.Int,
		CreatedAt:    createdAt.Time.Local(),
		UpdatedAt:    updatedAt.Time.Local(),
		DeletedAt:    deletedAt.Time.Local(),
	}

	return item, err
}

// Update Updates single record by ID field
func (con *RequestConn) Update(e *entity.Request) (int32, error) {
	query := `UPDATE request SET 
				title = $1, 
				content = $2, 
				status = $3, 
				position_id = $4, 
				department_id = $5,
				updated_by = $6, 
				updated_at = $7 WHERE id = $8`
	_, err := con.conn.Exec(context.Background(), query,
		e.Title,
		e.Content,
		e.Status,
		e.PositionID,
		e.DepartmentID,
		e.UpdatedBy,
		time.Now().Local(),
		e.ID,
	)
	if err != nil {
		return e.ID, err
	}
	return e.ID, err
}

// SoftDelete Softly delete single record by ID
func (con *RequestConn) SoftDelete(id, deletedBy int32) error {
	query := "UPDATE request SET deleted_by = $1, deleted_at = $2 WHERE id = $3"
	_, err := con.conn.Exec(context.Background(), query, deletedBy, time.Now().Local(), id)
	return err
}

// HardDelete Permanently delete single record by ID
func (con *RequestConn) HardDelete(id int32) error {
	query := "DELETE FROM request WHERE id = $1"
	_, err := con.conn.Exec(context.Background(), query, id)
	return err
}
