package robot

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed schema.sql
var schemaSQL string

// PostgresStore is a Postgres-backed Repository. It satisfies the exact
// same interface as the in-memory Store, so main.go can pick either one
// and nothing in the HTTP/website handlers needs to know or care.
type PostgresStore struct {
	pool *pgxpool.Pool
}

// NewPostgresStore connects to Postgres using connString (a standard
// "postgres://user:pass@host:port/dbname" URL) and ensures the schema
// exists before returning.
func NewPostgresStore(ctx context.Context, connString string) (*PostgresStore, error) {
	pool, err := pgxpool.New(ctx, connString)
	if err != nil {
		return nil, fmt.Errorf("connect to postgres: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	if _, err := pool.Exec(ctx, schemaSQL); err != nil {
		pool.Close()
		return nil, fmt.Errorf("apply schema: %w", err)
	}

	return &PostgresStore{pool: pool}, nil
}

// Close releases the underlying connection pool. Call this on shutdown.
func (s *PostgresStore) Close() {
	s.pool.Close()
}

var _ Repository = (*PostgresStore)(nil)

func (s *PostgresStore) CreateRobot(ctx context.Context, name string) (*Robot, error) {
	r := &Robot{
		ID:        newID("robot"),
		Name:      name,
		CreatedAt: time.Now(),
		Parts:     []*Part{},
	}

	_, err := s.pool.Exec(ctx,
		`INSERT INTO robots (id, name, created_at) VALUES ($1, $2, $3)`,
		r.ID, r.Name, r.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert robot: %w", err)
	}
	return r, nil
}

func (s *PostgresStore) ListRobots(ctx context.Context) ([]*Robot, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, name, created_at FROM robots ORDER BY created_at ASC`,
	)
	if err != nil {
		return nil, fmt.Errorf("query robots: %w", err)
	}
	defer rows.Close()

	robots := map[string]*Robot{}
	order := make([]string, 0)
	for rows.Next() {
		r := &Robot{Parts: []*Part{}}
		if err := rows.Scan(&r.ID, &r.Name, &r.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan robot: %w", err)
		}
		robots[r.ID] = r
		order = append(order, r.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read robots: %w", err)
	}

	if err := s.attachParts(ctx, robots); err != nil {
		return nil, err
	}

	out := make([]*Robot, 0, len(order))
	for _, id := range order {
		out = append(out, robots[id])
	}
	return out, nil
}

func (s *PostgresStore) GetRobot(ctx context.Context, id string) (*Robot, error) {
	r := &Robot{Parts: []*Part{}}
	err := s.pool.QueryRow(ctx,
		`SELECT id, name, created_at FROM robots WHERE id = $1`, id,
	).Scan(&r.ID, &r.Name, &r.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("query robot: %w", err)
	}

	robots := map[string]*Robot{r.ID: r}
	if err := s.attachParts(ctx, robots); err != nil {
		return nil, err
	}
	return r, nil
}

func (s *PostgresStore) DeleteRobot(ctx context.Context, id string) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM robots WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete robot: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PostgresStore) AddPart(ctx context.Context, robotID string, partType PartType, name string) (*Part, error) {
	var exists bool
	if err := s.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM robots WHERE id = $1)`, robotID,
	).Scan(&exists); err != nil {
		return nil, fmt.Errorf("check robot exists: %w", err)
	}
	if !exists {
		return nil, ErrNotFound
	}

	p := &Part{
		ID:        newID("part"),
		Type:      partType,
		Name:      name,
		Status:    StatusOK,
		CreatedAt: time.Now(),
	}
	_, err := s.pool.Exec(ctx,
		`INSERT INTO parts (id, robot_id, type, name, status, created_at) VALUES ($1, $2, $3, $4, $5, $6)`,
		p.ID, robotID, p.Type, p.Name, p.Status, p.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert part: %w", err)
	}
	return p, nil
}

func (s *PostgresStore) GetPart(ctx context.Context, robotID, partID string) (*Part, error) {
	p := &Part{}
	err := s.pool.QueryRow(ctx,
		`SELECT id, type, name, status, created_at FROM parts WHERE robot_id = $1 AND id = $2`,
		robotID, partID,
	).Scan(&p.ID, &p.Type, &p.Name, &p.Status, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("query part: %w", err)
	}
	return p, nil
}

func (s *PostgresStore) UpdatePartStatus(ctx context.Context, robotID, partID string, status PartStatus) (*Part, error) {
	tag, err := s.pool.Exec(ctx,
		`UPDATE parts SET status = $1 WHERE robot_id = $2 AND id = $3`,
		status, robotID, partID,
	)
	if err != nil {
		return nil, fmt.Errorf("update part: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrNotFound
	}
	return s.GetPart(ctx, robotID, partID)
}

func (s *PostgresStore) DeletePart(ctx context.Context, robotID, partID string) error {
	tag, err := s.pool.Exec(ctx,
		`DELETE FROM parts WHERE robot_id = $1 AND id = $2`, robotID, partID,
	)
	if err != nil {
		return fmt.Errorf("delete part: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// attachParts loads every part belonging to the given robots (keyed by
// robot ID) and appends each one onto its robot's Parts slice. One query
// for all robots, rather than one query per robot.
func (s *PostgresStore) attachParts(ctx context.Context, robots map[string]*Robot) error {
	if len(robots) == 0 {
		return nil
	}

	ids := make([]string, 0, len(robots))
	for id := range robots {
		ids = append(ids, id)
	}

	rows, err := s.pool.Query(ctx,
		`SELECT id, robot_id, type, name, status, created_at
		   FROM parts
		  WHERE robot_id = ANY($1)
		  ORDER BY created_at ASC`,
		ids,
	)
	if err != nil {
		return fmt.Errorf("query parts: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var p Part
		var robotID string
		if err := rows.Scan(&p.ID, &robotID, &p.Type, &p.Name, &p.Status, &p.CreatedAt); err != nil {
			return fmt.Errorf("scan part: %w", err)
		}
		if r, ok := robots[robotID]; ok {
			r.Parts = append(r.Parts, &p)
		}
	}
	return rows.Err()
}
