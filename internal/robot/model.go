package robot

import (
	"fmt"
	"time"
)

// PartType is one of the hardware part kinds a robot can be built from.
type PartType string

const (
	PartHead      PartType = "head"
	PartBody      PartType = "body"
	PartLeftHand  PartType = "left_hand"
	PartRightHand PartType = "right_hand"
	PartLeftLeg   PartType = "left_leg"
	PartRightLeg  PartType = "right_leg"
)

var validPartTypes = map[PartType]bool{
	PartHead:      true,
	PartBody:      true,
	PartLeftHand:  true,
	PartRightHand: true,
	PartLeftLeg:   true,
	PartRightLeg:  true,
}

// Valid reports whether t is one of the known part types.
func (t PartType) Valid() bool {
	return validPartTypes[t]
}

// PartStatus is the operational state of an attached part.
type PartStatus string

const (
	StatusOK      PartStatus = "ok"
	StatusDamaged PartStatus = "damaged"
)

var validPartStatuses = map[PartStatus]bool{
	StatusOK:      true,
	StatusDamaged: true,
}

func (s PartStatus) Valid() bool {
	return validPartStatuses[s]
}

// Part is a single hardware component attached to a Robot.
type Part struct {
	ID        string     `json:"id"`
	Type      PartType   `json:"type"`
	Name      string     `json:"name"`
	Status    PartStatus `json:"status"`
	CreatedAt time.Time  `json:"createdAt"`
}

// Robot is the main aggregate: an assembly of parts.
type Robot struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"createdAt"`
	Parts     []*Part   `json:"parts"`
}

// StatusSummary renders a short, human-readable status line for the robot.
// This is what the text-based status website will display per robot.
func (r *Robot) StatusSummary() string {
	if len(r.Parts) == 0 {
		return fmt.Sprintf("%s: no parts attached yet — empty chassis.", r.Name)
	}

	counts := map[PartType]int{}
	damaged := 0
	for _, p := range r.Parts {
		counts[p.Type]++
		if p.Status == StatusDamaged {
			damaged++
		}
	}

	state := "operational"
	if counts[PartHead] == 0 || counts[PartBody] == 0 {
		state = "incomplete"
	} else if damaged > 0 {
		state = "degraded"
	}

	return fmt.Sprintf(
		"%s: %s — head:%d body:%d left_hand:%d right_hand:%d left_leg:%d right_leg:%d (%d damaged)",
		r.Name, state,
		counts[PartHead], counts[PartBody],
		counts[PartLeftHand], counts[PartRightHand],
		counts[PartLeftLeg], counts[PartRightLeg],
		damaged,
	)
}
