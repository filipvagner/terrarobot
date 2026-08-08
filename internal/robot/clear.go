package robot

import (
	"context"
	"fmt"
)

// Clear deletes every robot (and, via cascade/ownership, its parts) from
// repo. Like Seed, it's built entirely from ListRobots/DeleteRobot, so it
// works against any backend without needing its own interface method.
func Clear(ctx context.Context, repo Repository) error {
	robots, err := repo.ListRobots(ctx)
	if err != nil {
		return fmt.Errorf("clear: list robots: %w", err)
	}
	for _, r := range robots {
		if err := repo.DeleteRobot(ctx, r.ID); err != nil {
			return fmt.Errorf("clear: delete robot %q: %w", r.ID, err)
		}
	}
	return nil
}
