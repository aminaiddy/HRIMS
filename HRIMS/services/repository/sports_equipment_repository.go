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

type SportsEquipmentConn struct {
	conn *pgxpool.Pool
}

func NewSportsEquipmentRepo() *SportsEquipmentConn {
	conn, err := database.Connect()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", err)
	}
	return &SportsEquipmentConn{conn: conn}
}

// Create Inserts new equipment
func (con *SportsEquipmentConn) Create(e *entity.SportsEquipment) (int32, error) {
	var id int32
	query := `INSERT INTO sports_equipment 
		(name, quantity, condition, location, last_maintenance_date, created_by, created_at) 
		VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id`

	err := con.conn.QueryRow(context.Background(), query,
		e.Name,
		e.Quantity,
		e.Condition,
		e.Location,
		e.LastMaintenanceDate,
		e.CreatedBy,
		time.Now(),
	).Scan(&id)

	return id, err
}

// List all equipment
func (con *SportsEquipmentConn) List() ([]*entity.SportsEquipment, error) {
	var (
		id                  pgtype.Int4
		name                pgtype.Text
		quantity            pgtype.Int4
		condition           pgtype.Text
		location            pgtype.Text
		lastMaintenanceDate pgtype.Timestamp
		createdBy           pgtype.Int4
		updatedBy           pgtype.Int4
		deletedBy           pgtype.Int4
		createdAt           pgtype.Timestamp
		updatedAt           pgtype.Timestamp
		deletedAt           pgtype.Timestamp
	)

	var items []*entity.SportsEquipment
	query := `SELECT id, name, quantity, condition, location, last_maintenance_date,
				created_by, updated_by, deleted_by, created_at, updated_at, deleted_at 
			  FROM sports_equipment WHERE deleted_at IS NULL`

	rows, err := con.conn.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}

	for rows.Next() {
		if err := rows.Scan(
			&id, &name, &quantity, &condition, &location, &lastMaintenanceDate,
			&createdBy, &updatedBy, &deletedBy, &createdAt, &updatedAt, &deletedAt,
		); err != nil {
			return nil, err
		}

		item := &entity.SportsEquipment{
			ID:                  id.Int,
			Name:                name.String,
			Quantity:            quantity.Int,
			Condition:           condition.String,
			Location:            location.String,
			LastMaintenanceDate: &lastMaintenanceDate.Time,
			CreatedBy:           createdBy.Int,
			UpdatedBy:           updatedBy.Int,
			DeletedBy:           deletedBy.Int,
			CreatedAt:           createdAt.Time,
			UpdatedAt:           updatedAt.Time,
			DeletedAt:           deletedAt.Time,
		}
		items = append(items, item)
	}

	return items, nil
}

// Get equipment by ID
func (con *SportsEquipmentConn) Get(id int32) (*entity.SportsEquipment, error) {
	var (
		name                pgtype.Text
		quantity            pgtype.Int4
		condition           pgtype.Text
		location            pgtype.Text
		lastMaintenanceDate pgtype.Timestamp
		createdBy           pgtype.Int4
		updatedBy           pgtype.Int4
		deletedBy           pgtype.Int4
		createdAt           pgtype.Timestamp
		updatedAt           pgtype.Timestamp
		deletedAt           pgtype.Timestamp
	)

	query := `SELECT name, quantity, condition, location, last_maintenance_date,
				created_by, updated_by, deleted_by, created_at, updated_at, deleted_at 
			  FROM sports_equipment WHERE id = $1 AND deleted_at IS NULL`

	var e entity.SportsEquipment
	err := con.conn.QueryRow(context.Background(), query, id).Scan(
		&name, &quantity, &condition, &location, &lastMaintenanceDate,
		&createdBy, &updatedBy, &deletedBy, &createdAt, &updatedAt, &deletedAt,
	)
	if err != nil {
		return nil, err
	}

	e = entity.SportsEquipment{
		ID:                  id,
		Name:                name.String,
		Quantity:            quantity.Int,
		Condition:           condition.String,
		Location:            location.String,
		LastMaintenanceDate: &lastMaintenanceDate.Time,
		CreatedBy:           createdBy.Int,
		UpdatedBy:           updatedBy.Int,
		DeletedBy:           deletedBy.Int,
		CreatedAt:           createdAt.Time,
		UpdatedAt:           updatedAt.Time,
		DeletedAt:           deletedAt.Time,
	}
	return &e, nil
}

// Update equipment
func (con *SportsEquipmentConn) Update(e *entity.SportsEquipment) (int32, error) {
	query := `UPDATE sports_equipment SET 
				name = $1,
				quantity = $2,
				condition = $3,
				location = $4,
				last_maintenance_date = $5,
				updated_by = $6,
				updated_at = $7
			  WHERE id = $8`

	_, err := con.conn.Exec(context.Background(), query,
		e.Name,
		e.Quantity,
		e.Condition,
		e.Location,
		e.LastMaintenanceDate,
		e.UpdatedBy,
		time.Now(),
		e.ID,
	)

	return e.ID, err
}

// SoftDelete equipment
func (con *SportsEquipmentConn) SoftDelete(id, deletedBy int32) error {
	query := "UPDATE sports_equipment SET deleted_by = $1, deleted_at = $2 WHERE id = $3"
	_, err := con.conn.Exec(context.Background(), query, deletedBy, time.Now(), id)
	return err
}

// HardDelete equipment
func (con *SportsEquipmentConn) HardDelete(id int32) error {
	query := "DELETE FROM sports_equipment WHERE id = $1"
	_, err := con.conn.Exec(context.Background(), query, id)
	return err
}
