#!/usr/bin/env bash
# =============================================================================
# apply-rulesets.sh: creates or updates the platform's organization rulesets.
#
# Usage: ./apply-rulesets.sh ORG BREAK_GLASS_TEAM [--dry-run]
#
# Each *.json file in this directory is one organization ruleset. The script
# looks up the break-glass team's ID, puts it in every bypass_actors entry, and
# then creates the ruleset or updates the one that has the same name. With
# --dry-run, it prints each request body and changes nothing.
#
# Requires gh, signed in as an organization owner, and jq.
# =============================================================================
set -euo pipefail

ORG=${1:?Usage: apply-rulesets.sh ORG BREAK_GLASS_TEAM [--dry-run]}
TEAM=${2:?Usage: apply-rulesets.sh ORG BREAK_GLASS_TEAM [--dry-run]}
DRY_RUN=${3:-}
DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

if [[ $DRY_RUN == --dry-run ]]; then
  team_id=0
else
  team_id=$(gh api "orgs/$ORG/teams/$TEAM" --jq .id)
fi

for file in "$DIR"/*.json; do
  body=$(jq --argjson id "$team_id" '(.bypass_actors[] | select(.actor_type == "Team")).actor_id = $id' "$file")
  name=$(jq -r .name <<<"$body")
  if [[ $DRY_RUN == --dry-run ]]; then
    echo "# $name"; echo "$body"; continue
  fi
  existing=$(gh api "orgs/$ORG/rulesets?per_page=100" --jq ".[] | select(.name == \"$name\") | .id")
  if [[ -n $existing ]]; then
    gh api -X PUT "orgs/$ORG/rulesets/$existing" --input - <<<"$body" >/dev/null
    echo "Updated ruleset $name ($existing)."
  else
    gh api -X POST "orgs/$ORG/rulesets" --input - <<<"$body" >/dev/null
    echo "Created ruleset $name."
  fi
done
