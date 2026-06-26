package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/lib/pq"
)

func (r *Repository) CreateEstate(ctx context.Context, input CreateEstateInput) (Estate, error) {
	var estate Estate
	err := r.Db.QueryRowContext(ctx, `
		INSERT INTO estates (length, width)
		VALUES ($1, $2)
		RETURNING id, length, width
	`, input.Length, input.Width).Scan(&estate.Id, &estate.Length, &estate.Width)
	if err != nil {
		return Estate{}, mapPostgresError(err)
	}
	return estate, nil
}

func (r *Repository) GetEstate(ctx context.Context, id string) (Estate, error) {
	var estate Estate
	err := r.Db.QueryRowContext(ctx, `
		SELECT id, length, width
		FROM estates
		WHERE id = $1
	`, id).Scan(&estate.Id, &estate.Length, &estate.Width)
	if errors.Is(err, sql.ErrNoRows) {
		return Estate{}, ErrNotFound
	}
	if err != nil {
		return Estate{}, err
	}
	return estate, nil
}

func (r *Repository) CreateTree(ctx context.Context, input CreateTreeInput) (Tree, error) {
	estate, err := r.GetEstate(ctx, input.EstateId)
	if err != nil {
		return Tree{}, err
	}
	if input.X < 1 || input.X > estate.Length || input.Y < 1 || input.Y > estate.Width {
		return Tree{}, ErrInvalidArgument
	}

	var tree Tree
	err = r.Db.QueryRowContext(ctx, `
		INSERT INTO trees (estate_id, x, y, height)
		VALUES ($1, $2, $3, $4)
		RETURNING id, estate_id, x, y, height
	`, input.EstateId, input.X, input.Y, input.Height).Scan(
		&tree.Id,
		&tree.EstateId,
		&tree.X,
		&tree.Y,
		&tree.Height,
	)
	if err != nil {
		return Tree{}, mapPostgresError(err)
	}
	return tree, nil
}

func (r *Repository) GetEstateStats(ctx context.Context, estateId string) (EstateStats, error) {
	if _, err := r.GetEstate(ctx, estateId); err != nil {
		return EstateStats{}, err
	}

	var stats EstateStats
	var max sql.NullInt64
	var min sql.NullInt64
	var median sql.NullFloat64
	err := r.Db.QueryRowContext(ctx, `
		SELECT
			COUNT(*)::int,
			MAX(height),
			MIN(height),
			percentile_cont(0.5) WITHIN GROUP (ORDER BY height)
		FROM trees
		WHERE estate_id = $1
	`, estateId).Scan(&stats.Count, &max, &min, &median)
	if err != nil {
		return EstateStats{}, err
	}
	if max.Valid {
		stats.Max = int(max.Int64)
	}
	if min.Valid {
		stats.Min = int(min.Int64)
	}
	if median.Valid {
		stats.Median = median.Float64
	}
	return stats, nil
}

func (r *Repository) ListTrees(ctx context.Context, estateId string) ([]Tree, error) {
	if _, err := r.GetEstate(ctx, estateId); err != nil {
		return nil, err
	}

	rows, err := r.Db.QueryContext(ctx, `
		SELECT id, estate_id, x, y, height
		FROM trees
		WHERE estate_id = $1
		ORDER BY y, x
	`, estateId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var trees []Tree
	for rows.Next() {
		var tree Tree
		if err := rows.Scan(&tree.Id, &tree.EstateId, &tree.X, &tree.Y, &tree.Height); err != nil {
			return nil, err
		}
		trees = append(trees, tree)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return trees, nil
}

func mapPostgresError(err error) error {
	var pqErr *pq.Error
	if !errors.As(err, &pqErr) {
		return err
	}
	switch pqErr.Code.Name() {
	case "check_violation":
		return ErrInvalidArgument
	case "unique_violation":
		return ErrConflict
	case "foreign_key_violation":
		return ErrNotFound
	default:
		return err
	}
}
