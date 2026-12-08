#!/usr/bin/env bash
set -euo pipefail

# ═══════════════════════════════════════════════════════════════════
# ROLLBACK — restore previous git commit and redeploy
#   Usage:  bash scripts/rollback.sh [commit-sha]
#
# If commit-sha is not provided, rolls back to HEAD~1.
# Handles root-owned data files gracefully (e.g. manual_catalog.sync_state.json).
# ═══════════════════════════════════════════════════════════════════

APP_DIR="${APP_DIR:-$HOME/flashlight-ratings}"
if command -v docker-compose >/dev/null 2>&1; then
  COMPOSE="docker-compose"
elif docker compose version >/dev/null 2>&1; then
  COMPOSE="docker compose"
else
  COMPOSE="docker-compose"
fi

ROLLBACK_TO="${1:-HEAD~1}"

echo "═══ FlashlightRatings — Rollback ═══"
echo "  dir:     ${APP_DIR}"
echo "  current: $(git -C "${APP_DIR}" rev-parse --short HEAD)"
echo "  target:  ${ROLLBACK_TO}"
echo ""

if [[ ! -d "${APP_DIR}/.git" ]]; then
  echo "ERROR: ${APP_DIR} is not a git repo"
  exit 1
fi

cd "${APP_DIR}"

# Resolve target commit
if ! ROLLBACK_SHA=$(git rev-parse "${ROLLBACK_TO}" 2>/dev/null); then
  echo "ERROR: Cannot resolve '${ROLLBACK_TO}' to a commit"
  exit 1
fi
ROLLBACK_SHORT=$(git rev-parse --short "${ROLLBACK_SHA}")

# Confirm
echo "About to roll back to: ${ROLLBACK_SHORT} (${ROLLBACK_TO})"
echo "This will:"
echo "  1. Stop all containers"
echo "  2. Reset git to ${ROLLBACK_SHORT}"
echo "  3. Redeploy from that commit"
echo ""
read -p "Continue? [y/N] " -n 1 -r
echo
if [[ ! $REPLY =~ ^[Yy]$ ]]; then
  echo "Rollback cancelled"
  exit 0
fi

# ── Stop containers ─────────────────────────────────────────────────
echo "→ Stopping containers..."
${COMPOSE} down --remove-orphans --timeout 30

# ── Handle root-owned data files ────────────────────────────────────
# catalog-sync creates data/manual_catalog.sync_state.json as root.
# If git reset tries to remove it, the operation fails with permission denied.
# Skip identical files, or restore via container after reset.
echo "→ Checking for root-owned data files..."
ROOT_OWNED_FILES=()
if [[ -f data/manual_catalog.sync_state.json ]]; then
  if ! [[ -w data/manual_catalog.sync_state.json ]]; then
    # Check if file exists in target commit and is identical
    TARGET_BLOB=$(git rev-parse "${ROLLBACK_SHA}:data/manual_catalog.sync_state.json" 2>/dev/null || echo "")
    CURRENT_BLOB=$(git hash-object data/manual_catalog.sync_state.json 2>/dev/null || echo "")
    if [[ -n "${TARGET_BLOB}" ]] && [[ "${TARGET_BLOB}" == "${CURRENT_BLOB}" ]]; then
      echo "  ✓ data/manual_catalog.sync_state.json is identical to target, keeping it"
    else
      echo "  ⚠ data/manual_catalog.sync_state.json is root-owned and differs from target"
      ROOT_OWNED_FILES+=("data/manual_catalog.sync_state.json")
    fi
  fi
fi

# Remove root-owned files that differ from target
for file in "${ROOT_OWNED_FILES[@]}"; do
  echo "  → Removing root-owned file: ${file}"
  if docker run --rm -v "${PWD}:/work" alpine:3.20 rm -f "/work/${file}"; then
    echo "    ✓ removed via container"
  else
    echo "    ✗ failed to remove (manual cleanup may be needed)"
  fi
done

# ── Reset git ───────────────────────────────────────────────────────
echo "→ Resetting git to ${ROLLBACK_SHORT}..."
git reset --hard "${ROLLBACK_SHA}"
echo "  ✓ now at: $(git rev-parse --short HEAD)"

# ── Redeploy ────────────────────────────────────────────────────────
echo ""
echo "→ Redeploying from ${ROLLBACK_SHORT}..."
exec bash scripts/deploy.sh
