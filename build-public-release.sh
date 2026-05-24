#!/bin/bash
set -euo pipefail

PUBLIC_MIGRATIONS_DIR=${PUBLIC_MIGRATIONS_DIR:-}
OUTPUT_DIR=${PUBLIC_OUTPUT_DIR:-out-public}
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
FRONTEND_DIR=${FRONTEND_DIR:-"$ROOT_DIR/../hh-eap-simulator-community"}
cd "$ROOT_DIR"

if [ -z "$PUBLIC_MIGRATIONS_DIR" ]; then
    echo "PUBLIC_MIGRATIONS_DIR is required."
    echo "Public release builds must use a reviewed, sanitized migration directory."
    exit 1
fi

if [ ! -d "$PUBLIC_MIGRATIONS_DIR" ]; then
    echo "Sanitized migration directory not found: $PUBLIC_MIGRATIONS_DIR"
    exit 1
fi
if [ ! -f "$FRONTEND_DIR/package.json" ]; then
    echo "Frontend repository not found: $FRONTEND_DIR"
    echo "Set FRONTEND_DIR to a reviewed hh-eap-simulator-community checkout."
    exit 1
fi

PRIVATE_MIGRATIONS_DIR="$(readlink -f backend/migrations)"
RELEASE_MIGRATIONS_DIR="$(readlink -f "$PUBLIC_MIGRATIONS_DIR")"
if [ "$PRIVATE_MIGRATIONS_DIR" = "$RELEASE_MIGRATIONS_DIR" ]; then
    echo "Refusing to package backend/migrations in a public release."
    exit 1
fi

GO_CMD=${GO_CMD:-go}
command -v npm >/dev/null 2>&1 || { echo "npm is required."; exit 1; }
"$GO_CMD" version >/dev/null

rm -rf "$OUTPUT_DIR"
mkdir -p "$OUTPUT_DIR/frontend" "$OUTPUT_DIR/database"

echo "Building frontend..."
(cd "$FRONTEND_DIR" && npm ci && npm run build)
cp -r "$FRONTEND_DIR/dist" "$OUTPUT_DIR/frontend/"
rm -f "$OUTPUT_DIR/frontend/dist/checklist_template.xlsm"

echo "Building backend binary for the current platform..."
(cd backend && "$GO_CMD" test ./... && "$GO_CMD" build -o "../$OUTPUT_DIR/eap-simulator" .)

echo "Packaging reviewed public migrations..."
cp -r "$PUBLIC_MIGRATIONS_DIR" "$OUTPUT_DIR/migrations"

cp config.example.env "$OUTPUT_DIR/config.example.env"
cp VERSION "$OUTPUT_DIR/" 2>/dev/null || true

cat > "$OUTPUT_DIR/README.txt" <<'EOF'
HH EAP Simulator binary distribution

This package contains a prebuilt backend binary and matching frontend assets.
Before first start, configure:
  JWT_SECRET                 required, at least 32 characters
  INITIAL_ADMIN_PASSWORD     required for new databases, at least 12 characters
  DB_KEY                     optional, but production should use a unique stable key
  PORT                       optional, defaults to 8080

Create config.env from config.example.env, or provide the same keys as
environment variables. Environment variables take precedence over config.env.
If DB_KEY is omitted or empty, the built-in local default key is used.

Example:
  cp config.example.env config.env
  ./eap-simulator
EOF

echo "Public release package prepared in $OUTPUT_DIR"
