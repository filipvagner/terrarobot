package robot

import "context"

// Repository is everything the HTTP and website handlers need from a data
// backend. Store (in-memory) implements it today; PostgresStore implements
// the same interface so main.go can choose either one without any handler
// code changing.
//
// Every method takes a context so a real backend (Postgres) can respect
// request cancellation/timeouts — handlers pass r.Context() through. The
// in-memory Store doesn't need it for anything but accepts it too, so both
// implementations share one signature.
type Repository interface {
	CreateRobot(ctx context.Context, name string) (*Robot, error)
	ListRobots(ctx context.Context) ([]*Robot, error)
	GetRobot(ctx context.Context, id string) (*Robot, error)
	DeleteRobot(ctx context.Context, id string) error

	AddPart(ctx context.Context, robotID string, partType PartType, name string) (*Part, error)
	GetPart(ctx context.Context, robotID, partID string) (*Part, error)
	UpdatePartStatus(ctx context.Context, robotID, partID string, status PartStatus) (*Part, error)
	DeletePart(ctx context.Context, robotID, partID string) error
}

// compile-time check that Store satisfies Repository.
var _ Repository = (*Store)(nil)
