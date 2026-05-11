#!/usr/bin/env bash
# PostToolUse hook: run golangci-lint after every Go file edit.
# Exits 2 (blocking) if lint reports errors so the agent must fix them before continuing.
#
# Input (stdin): JSON object with at least:
#   { "tool_name": "...", "tool_input": { "filePath": "..." } }

set -euo pipefail

INPUT=$(cat)

# Identify the edited file path from the tool input.
TOOL_NAME=$(echo "$INPUT" | jq -r '.tool_name // ""')
FILE_PATH=$(echo "$INPUT" | jq -r '.tool_input.filePath // .tool_input.path // ""')

# Only act on file-write tools.
case "$TOOL_NAME" in
  replace_string_in_file|create_file|str_replace_editor|write_file)
    ;;
  *)
    exit 0
    ;;
esac

# Skip non-Go files.
if [[ "$FILE_PATH" != *.go ]]; then
  exit 0
fi

# Run golangci-lint (no auto-fix — agent should apply fixes explicitly).
OUTPUT=$(golangci-lint run --fix=false 2>&1) || {
  printf '%s\n\ngolangci-lint found issues after editing %s — fix before continuing.\n' \
    "$OUTPUT" "$FILE_PATH" >&2
  # Emit a blocking decision on stdout so the agent sees the reason.
  echo '{"decision":"block","reason":"golangci-lint errors detected — see stderr for details"}'
  exit 2
}
