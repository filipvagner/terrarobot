package robot

import (
	"context"
	"fmt"
	"math/rand/v2"
)

var seedNames = []string{
	"WALL-E", "Bumblebee", "Optimus", "T-800", "Astro Boy", "K-9",
	"Gort", "Marvin", "HAL-9000", "Baymax", "Johnny Five", "Vision",
	"Ultron", "Robby", "Data", "Bender",
}

var allPartTypes = []PartType{PartHead, PartBody, PartLeftHand, PartRightHand, PartLeftLeg, PartRightLeg}

// Seed populates repo with 10 sample robots via the Repository interface —
// works against any backend (in-memory or Postgres) since it only calls
// CreateRobot/AddPart, same as the HTTP handlers do.
//
// At least 2 robots get only a name (no parts), at least 2 get all six
// parts, and the remaining 6 get a random subset — so a single click gives
// a realistic mix to explore the website/API with.
func Seed(ctx context.Context, repo Repository) error {
	const total = 10
	names := randomNames(total)

	for i, name := range names {
		robo, err := repo.CreateRobot(ctx, name)
		if err != nil {
			return fmt.Errorf("seed: create robot %q: %w", name, err)
		}

		var types []PartType
		switch {
		case i < 2: // guaranteed: name only
			types = nil
		case i < 4: // guaranteed: fully assembled
			types = allPartTypes
		default: // the rest: random subset, 0-6 parts
			types = randomPartSubset()
		}

		for _, t := range types {
			if _, err := repo.AddPart(ctx, robo.ID, t, defaultPartName(t)); err != nil {
				return fmt.Errorf("seed: add part %q to %q: %w", t, name, err)
			}
		}
	}
	return nil
}

// randomNames returns n names drawn from seedNames, each with a random
// numeric suffix so repeated seed runs don't collide.
func randomNames(n int) []string {
	pool := make([]string, len(seedNames))
	copy(pool, seedNames)
	rand.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })

	out := make([]string, n)
	for i := range n {
		out[i] = fmt.Sprintf("%s-%03d", pool[i%len(pool)], rand.IntN(1000))
	}
	return out
}

// randomPartSubset picks each part type independently with ~50% odds.
func randomPartSubset() []PartType {
	var out []PartType
	for _, t := range allPartTypes {
		if rand.IntN(2) == 0 {
			out = append(out, t)
		}
	}
	return out
}

func defaultPartName(t PartType) string {
	switch t {
	case PartHead:
		return "Head"
	case PartBody:
		return "Chassis"
	case PartLeftHand:
		return "Left Hand"
	case PartRightHand:
		return "Right Hand"
	case PartLeftLeg:
		return "Left Leg"
	case PartRightLeg:
		return "Right Leg"
	default:
		return string(t)
	}
}
