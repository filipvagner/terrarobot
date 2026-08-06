#!/usr/bin/env bash
# Manual smoke-test commands for the terrarobot API.
# Not meant to be run top-to-bottom as a script (step 1 starts a server
# and blocks the terminal) — copy/paste one command at a time instead.
#
# Run step 1 in its own terminal window/tab and leave it running.
# Run everything else in a second terminal.

# ---------------------------------------------------------------------------
# 1. Start the server (run this in its own terminal, leave it running)
# ---------------------------------------------------------------------------
go run ./cmd/server


# ---------------------------------------------------------------------------
# 2. Create a robot — only "name" is required. Parts (head, body, hands,
#    legs) are optional and can be attached later, one at a time.
# ---------------------------------------------------------------------------
curl -s -X POST localhost:8080/robots -d '{"name":"R2-Fixit"}'

# The response includes an "id", e.g. "robot_887d7da5e08a".
# Copy it and export it so the rest of the commands below can use it:
export ROBOT_ID="paste-the-robot-id-here"


# ---------------------------------------------------------------------------
# 3. List all robots
# ---------------------------------------------------------------------------
curl -s localhost:8080/robots


# ---------------------------------------------------------------------------
# 4. Get one robot (full JSON, including its parts)
# ---------------------------------------------------------------------------
curl -s localhost:8080/robots/$ROBOT_ID


# ---------------------------------------------------------------------------
# 5. Attach parts, one at a time — all optional, run whichever you like.
#    Valid types: head, body, left_hand, right_hand, left_leg, right_leg
# ---------------------------------------------------------------------------
curl -s -X POST localhost:8080/robots/$ROBOT_ID/parts -d '{"type":"head","name":"Optical Head v1"}'
curl -s -X POST localhost:8080/robots/$ROBOT_ID/parts -d '{"type":"body","name":"Chassis"}'
curl -s -X POST localhost:8080/robots/$ROBOT_ID/parts -d '{"type":"left_hand","name":"Left Hand"}'
curl -s -X POST localhost:8080/robots/$ROBOT_ID/parts -d '{"type":"right_hand","name":"Right Hand"}'
curl -s -X POST localhost:8080/robots/$ROBOT_ID/parts -d '{"type":"left_leg","name":"Left Leg"}'
curl -s -X POST localhost:8080/robots/$ROBOT_ID/parts -d '{"type":"right_leg","name":"Right Leg"}'

# Each response includes a part "id", e.g. "part_39264daffe4d" — copy one
# if you want to try steps 7/8 below:
export PART_ID="paste-a-part-id-here"


# ---------------------------------------------------------------------------
# 6. Check the robot's text status (this is what the future status
#    website will display)
# ---------------------------------------------------------------------------
curl -s localhost:8080/robots/$ROBOT_ID/status


# ---------------------------------------------------------------------------
# 7. List just the parts attached to a robot
# ---------------------------------------------------------------------------
curl -s localhost:8080/robots/$ROBOT_ID/parts


# ---------------------------------------------------------------------------
# 8. Mark a part as damaged (or set it back to "ok")
# ---------------------------------------------------------------------------
curl -s -X PATCH localhost:8080/robots/$ROBOT_ID/parts/$PART_ID -d '{"status":"damaged"}'
curl -s -X PATCH localhost:8080/robots/$ROBOT_ID/parts/$PART_ID -d '{"status":"ok"}'


# ---------------------------------------------------------------------------
# 9. Remove a part
# ---------------------------------------------------------------------------
curl -s -X DELETE localhost:8080/robots/$ROBOT_ID/parts/$PART_ID


# ---------------------------------------------------------------------------
# 10. Delete the robot entirely
# ---------------------------------------------------------------------------
curl -s -X DELETE localhost:8080/robots/$ROBOT_ID

# ---------------------------------------------------------------------------
# 11. Kill the server process
# ---------------------------------------------------------------------------
lsof -ti :8080 | xargs kill -9
