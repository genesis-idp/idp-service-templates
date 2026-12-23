#!/usr/bin/env bash
# =============================================================================
# check-required-checks.sh: proves a ruleset's required checks can pass.
#
# Usage: ./check-required-checks.sh RULESET WORKFLOW CALLER...
#
# A required status check named after a job that doesn't exist blocks every
# merge in the organization. GitHub names a reusable workflow's checks
# "<caller job ID> / <called job ID>", so this script checks that each required
# context matches a caller job in every CALLER workflow and a job in WORKFLOW
# that runs on pull requests.
# =============================================================================
set -euo pipefail

RULESET=${1:?Usage: check-required-checks.sh RULESET WORKFLOW CALLER...}
WORKFLOW=${2:?Usage: check-required-checks.sh RULESET WORKFLOW CALLER...}
shift 2
rc=0

while IFS= read -r context; do
  caller_job=${context%% / *}
  called_job=${context#* / }
  for caller in "$@"; do
    if [[ $(yq ".jobs.\"$caller_job\".uses // \"\"" "$caller") != *"/$(basename "$WORKFLOW")@"* ]]; then
      echo "  $caller: job '$caller_job' doesn't call $(basename "$WORKFLOW")."; rc=1
    fi
  done
  if [[ $(yq ".jobs | has(\"$called_job\")" "$WORKFLOW") != true ]]; then
    echo "  $WORKFLOW has no job '$called_job'."; rc=1
  elif [[ $(yq ".jobs.\"$called_job\".if // \"\"" "$WORKFLOW") == *"github.event_name == 'push'"* ]]; then
    echo "  Job '$called_job' doesn't run on pull requests, so it can never pass."; rc=1
  else
    echo "  Required check '$context' exists and runs on pull requests."
  fi
done < <(jq -r '.rules[] | select(.type == "required_status_checks") | .parameters.required_status_checks[].context' "$RULESET")

exit $rc
