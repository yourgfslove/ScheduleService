package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"schedule-service/internal/model"
)

type WashingMachineRepo struct {
	pool *pgxpool.Pool
}

func NewWashingMachineRepo(pool *pgxpool.Pool) *WashingMachineRepo {
	return &WashingMachineRepo{pool: pool}
}

func (r *WashingMachineRepo) Create(ctx context.Context, wm *model.WashingMachine) (string, error) {
	var id string
	err := r.pool.QueryRow(ctx,
		`INSERT INTO washing_machines (dormitory_id, location) VALUES ($1, $2) RETURNING id`,
		wm.DormitoryID, wm.Location,
	).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("insert washing machine: %w", err)
	}
	return id, nil
}

func (r *WashingMachineRepo) Update(ctx context.Context, wm *model.WashingMachine) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE washing_machines SET location=$2 WHERE id=$1`, wm.ID, wm.Location,
	)
	if err != nil {
		return fmt.Errorf("update washing machine: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("washing machine not found")
	}
	return nil
}

func (r *WashingMachineRepo) Delete(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM washing_machines WHERE id=$1`, id)
	if err != nil {
		return fmt.Errorf("delete washing machine: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("washing machine not found")
	}
	return nil
}

func (r *WashingMachineRepo) GetByID(ctx context.Context, id string) (*model.WashingMachine, error) {
	wm := &model.WashingMachine{}
	err := r.pool.QueryRow(ctx,
		`SELECT id, dormitory_id, location, created_at FROM washing_machines WHERE id=$1`, id,
	).Scan(&wm.ID, &wm.DormitoryID, &wm.Location, &wm.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get washing machine: %w", err)
	}
	return wm, nil
}

func (r *WashingMachineRepo) ListByDormitory(ctx context.Context, dormitoryID string) ([]model.WashingMachine, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, dormitory_id, location, created_at
		 FROM washing_machines WHERE dormitory_id=$1 ORDER BY created_at`, dormitoryID)
	if err != nil {
		return nil, fmt.Errorf("list washing machines: %w", err)
	}
	defer rows.Close()

	var list []model.WashingMachine
	for rows.Next() {
		var wm model.WashingMachine
		if err := rows.Scan(&wm.ID, &wm.DormitoryID, &wm.Location, &wm.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan washing machine: %w", err)
		}
		list = append(list, wm)
	}
	return list, rows.Err()
}
