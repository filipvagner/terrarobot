#!/usr/bin/env bash
# Manual smoke-test commands for the terrarobot API.
# Not meant to be run top-to-bottom as a script (steps 1/2 start long-running
# processes and block the terminal) — copy/paste one command at a time instead.
#
# Run steps 1-2 in their own terminal window/tab and leave them running.
# Run everything else in a second terminal.
#
# ---------------------------------------------------------------------------
# Option A: run EVERYTHING in Docker (app + Postgres, no local Go needed).
# Rebuilds the app image on every code change, so it's slower to iterate
# with than Option B below, but closest to how this will run in Azure.
# ---------------------------------------------------------------------------
#   docker compose up -d --build
#   curl localhost:8080/
#   docker compose down          # stop both containers when done
#
# If the container is still serving an old version after --build, BuildKit
# reused a stale cached layer instead of picking up your latest source.
# Fix (cheaper option first):
#   docker compose up -d --force-recreate --build app
#   docker compose build --no-cache app && docker compose up -d app
# Sanity check what's actually running/served:
#   docker images terrarobot-app --format '{{.ID}}  {{.CreatedSince}}'
#   curl -s localhost:8080/ | grep 'Seed Database'
# If a rebuild doesn't fix it, hard-refresh the browser tab (Cmd+Shift+R) —
# it might just be a cached page, not a stale container.
#
# ---------------------------------------------------------------------------
# Option B (steps 0-1 below): Postgres in Docker, app via `go run` locally.
# Faster iteration — no image rebuild per change. This is what the rest of
# this file assumes.
# ---------------------------------------------------------------------------

# ---------------------------------------------------------------------------
# 0. Start local Postgres only (optional — skip this and step 1's
#    DATABASE_URL export if you just want the in-memory store; data resets
#    on restart).
# ---------------------------------------------------------------------------
docker compose up -d postgres
export DATABASE_URL="postgres://terrarobot:terrarobot@localhost:5432/terrarobot?sslmode=disable"


# ---------------------------------------------------------------------------
# 1. Start the server (run this in its own terminal, leave it running).
#    Picks up $DATABASE_URL from step 0 if it's set in this terminal too.
# ---------------------------------------------------------------------------
go run ./cmd/server


# ---------------------------------------------------------------------------
# 2. Regenerate the Swagger/OpenAPI docs — only needed after adding or
#    changing a handler's @swag annotations in internal/robot/handlers.go.
#    View the result at http://localhost:8080/swagger/index.html
#
#    One-time setup if `swag` isn't installed yet (installs to $GOPATH/bin,
#    which may not be on your PATH — using the full path below sidesteps that):
#      go install github.com/swaggo/swag/cmd/swag@latest
# ---------------------------------------------------------------------------
"$(go env GOPATH)/bin/swag" init --generalInfo cmd/server/main.go --output docs --parseInternal


# ---------------------------------------------------------------------------
# 3. Create a robot — only "name" is required. Parts (head, body, hands,
#    legs) are optional and can be attached later, one at a time.
# ---------------------------------------------------------------------------
curl -s -X POST localhost:8080/robots -d '{"name":"R2-Fixit"}'

# The response includes an "id", e.g. "robot_887d7da5e08a".
# Copy it and export it so the rest of the commands below can use it:
export ROBOT_ID="paste-the-robot-id-here"


# ---------------------------------------------------------------------------
# 4. List all robots
# ---------------------------------------------------------------------------
curl -s localhost:8080/robots


# ---------------------------------------------------------------------------
# 5. Get one robot (full JSON, including its parts)
# ---------------------------------------------------------------------------
curl -s localhost:8080/robots/$ROBOT_ID


# ---------------------------------------------------------------------------
# 6. Attach parts, one at a time — all optional, run whichever you like.
#    Valid types: head, body, left_hand, right_hand, left_leg, right_leg
# ---------------------------------------------------------------------------
curl -s -X POST localhost:8080/robots/$ROBOT_ID/parts -d '{"type":"head","name":"Optical Head v1"}'
curl -s -X POST localhost:8080/robots/$ROBOT_ID/parts -d '{"type":"body","name":"Chassis"}'
curl -s -X POST localhost:8080/robots/$ROBOT_ID/parts -d '{"type":"left_hand","name":"Left Hand"}'
curl -s -X POST localhost:8080/robots/$ROBOT_ID/parts -d '{"type":"right_hand","name":"Right Hand"}'
curl -s -X POST localhost:8080/robots/$ROBOT_ID/parts -d '{"type":"left_leg","name":"Left Leg"}'
curl -s -X POST localhost:8080/robots/$ROBOT_ID/parts -d '{"type":"right_leg","name":"Right Leg"}'

# Each response includes a part "id", e.g. "part_39264daffe4d" — copy one
# if you want to try steps 8/9 below:
export PART_ID="paste-a-part-id-here"


# ---------------------------------------------------------------------------
# 7. Check the robot's text status (this is what the future status
#    website will display)
# ---------------------------------------------------------------------------
curl -s localhost:8080/robots/$ROBOT_ID/status


# ---------------------------------------------------------------------------
# 8. List just the parts attached to a robot
# ---------------------------------------------------------------------------
curl -s localhost:8080/robots/$ROBOT_ID/parts


# ---------------------------------------------------------------------------
# 9. Mark a part as damaged (or set it back to "ok")
# ---------------------------------------------------------------------------
curl -s -X PATCH localhost:8080/robots/$ROBOT_ID/parts/$PART_ID -d '{"status":"damaged"}'
curl -s -X PATCH localhost:8080/robots/$ROBOT_ID/parts/$PART_ID -d '{"status":"ok"}'


# ---------------------------------------------------------------------------
# 10. Remove a part
# ---------------------------------------------------------------------------
curl -s -X DELETE localhost:8080/robots/$ROBOT_ID/parts/$PART_ID


# ---------------------------------------------------------------------------
# 11. Delete the robot entirely
# ---------------------------------------------------------------------------
curl -s -X DELETE localhost:8080/robots/$ROBOT_ID

# ---------------------------------------------------------------------------
# 12. Check what's listening on 8080 (useful before killing it, or to
#     confirm it's actually down after step 13).
# ---------------------------------------------------------------------------
lsof -i :8080

# ---------------------------------------------------------------------------
# 13. Kill the server process
# ---------------------------------------------------------------------------
lsof -ti :8080 | xargs kill -9

# ---------------------------------------------------------------------------
# 14. Stop local Postgres (only if you started it in step 0).
#     Add -v to also wipe the data volume for a clean slate next time.
# ---------------------------------------------------------------------------
docker compose down
