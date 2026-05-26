#!/bin/bash
# File: scripts/migrate.sh
# Database migration helper
# Usage: ./scripts/migrate.sh [up|down|force|version] [count]

set -euo pipefail

MIGRATIONS_DIR="${MIGRATIONS_DIR:-migrations}"
DATABASE_URL="${DATABASE_URL:-postgres://postgres:postgres@localhost:5432/goprodserver?sslmode=disable}"

usage() {
    echo "Usage: $0 [up|down|force <version>|version]"
    echo ""
    echo "Commands:"
    echo "  up              Apply all pending migrations"
    echo "  down [N]        Roll back N migrations (default: 1)"
    echo "  force <version> Force set migration version"
    echo "  version         Show current migration version"
    exit 1
}

if [ $# -eq 0 ]; then
    usage
fi

CMD="${1:-up}"

case "$CMD" in
    up)
        echo "Running migrations up..."
        migrate -path "${MIGRATIONS_DIR}" -database "${DATABASE_URL}" up
        ;;
    down)
        N="${2:-1}"
        echo "Rolling back ${N} migration(s)..."
        migrate -path "${MIGRATIONS_DIR}" -database "${DATABASE_URL}" down "${N}"
        ;;
    force)
        if [ -z "${2:-}" ]; then
            echo "Error: version number required"
            usage
        fi
        echo "Forcing migration version to ${2}..."
        migrate -path "${MIGRATIONS_DIR}" -database "${DATABASE_URL}" force "${2}"
        ;;
    version)
        migrate -path "${MIGRATIONS_DIR}" -database "${DATABASE_URL}" version
        ;;
    *)
        usage
        ;;
esac
