package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"schedule-service/internal/model"
)

type ShowerRepo struct {
	pool *pgxpool.Pool
}

func NewShowerRepo(pool *pgxpool.Pool) *ShowerRepo {
	return &ShowerRepo{pool: pool}
}

func (r *ShowerRepo) Create(ctx context.Context, s *model.Shower) (string, error) {
	data, err := json.Marshal(s.Schedule)
	if err != nil {
		return "", fmt.Errorf("marshal schedule: %w", err)
	}
	var id string
	err = r.pool.QueryRow(ctx,
		`INSERT INTO showers (dormitory_id, location, schedule)
		 VALUES ($1, $2, $3::jsonb)
		 RETURNING id`,
		s.DormitoryID, s.Location, string(data),
	).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("insert shower: %w", err)
	}
	return id, nil
}

func (r *ShowerRepo) Update(ctx context.Context, s *model.Shower) error {
	data, err := json.Marshal(s.Schedule)
	if err != nil {
		return fmt.Errorf("marshal schedule: %w", err)
	}
	tag, err := r.pool.Exec(ctx,
		`UPDATE showers SET location=$2, schedule=$3::jsonb WHERE id=$1`,
		s.ID, s.Location, string(data),
	)
	if err != nil {
		return fmt.Errorf("update shower: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("shower not found")
	}
	return nil
}

func (r *ShowerRepo) Delete(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM showers WHERE id=$1`, id)
	if err != nil {
		return fmt.Errorf("delete shower: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("shower not found")
	}
	return nil
}

func (r *ShowerRepo) GetByID(ctx context.Context, id string) (*model.Shower, error) {
	s := &model.Shower{}
	var raw []byte
	err := r.pool.QueryRow(ctx,
		`SELECT id, dormitory_id, location, schedule, created_at FROM showers WHERE id=$1`, id,
	).Scan(&s.ID, &s.DormitoryID, &s.Location, &raw, &s.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get shower: %w", err)
	}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &s.Schedule)
	}
	return s, nil
}

func (r *ShowerRepo) ListByDormitory(ctx context.Context, dormitoryID string) ([]model.Shower, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, dormitory_id, location, schedule, created_at
		 FROM showers WHERE dormitory_id=$1 ORDER BY created_at`, dormitoryID)
	if err != nil {
		return nil, fmt.Errorf("list showers: %w", err)
	}
	defer rows.Close()

	var list []model.Shower
	for rows.Next() {
		var s model.Shower
		var raw []byte
		if err := rows.Scan(&s.ID, &s.DormitoryID, &s.Location, &raw, &s.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan shower: %w", err)
		}
		if len(raw) > 0 {
			_ = json.Unmarshal(raw, &s.Schedule)
		}
		list = append(list, s)
	}
	return list, rows.Err()
}
