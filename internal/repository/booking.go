package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"schedule-service/internal/model"
)

type BookingRepo struct {
	pool *pgxpool.Pool
}

func NewBookingRepo(pool *pgxpool.Pool) *BookingRepo {
	return &BookingRepo{pool: pool}
}

func (r *BookingRepo) Create(ctx context.Context, b *model.Booking) (string, error) {
	var id string
	err := r.pool.QueryRow(ctx,
		`INSERT INTO washing_machine_bookings (washing_machine_id, user_id, booking_date, from_minutes, till_minutes)
		 VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		b.WashingMachineID, b.UserID, b.BookingDate, b.FromMinutes, b.TillMinutes,
	).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("insert booking: %w", err)
	}
	return id, nil
}

// Delete removes a booking identified by machine id, date and from_minutes.
func (r *BookingRepo) Delete(ctx context.Context, machineID string, date time.Time, fromMinutes int32) error {
	tag, err := r.pool.Exec(ctx,
		`DELETE FROM washing_machine_bookings
		 WHERE washing_machine_id=$1 AND booking_date=$2 AND from_minutes=$3`,
		machineID, date, fromMinutes,
	)
	if err != nil {
		return fmt.Errorf("delete booking: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("booking not found")
	}
	return nil
}

// ListLast7Days returns all bookings for the machine for [today-6, today].
func (r *BookingRepo) ListLast7Days(ctx context.Context, machineID string) ([]model.Booking, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, washing_machine_id, user_id, booking_date, from_minutes, till_minutes, created_at
		 FROM washing_machine_bookings
		 WHERE washing_machine_id=$1 AND booking_date >= (CURRENT_DATE - INTERVAL '6 days')
		 ORDER BY booking_date, from_minutes`, machineID,
	)
	if err != nil {
		return nil, fmt.Errorf("list bookings: %w", err)
	}
	defer rows.Close()

	var list []model.Booking
	for rows.Next() {
		var b model.Booking
		if err := rows.Scan(&b.ID, &b.WashingMachineID, &b.UserID, &b.BookingDate, &b.FromMinutes, &b.TillMinutes, &b.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan booking: %w", err)
		}
		list = append(list, b)
	}
	return list, rows.Err()
}
