#!/bin/bash
set -euo pipefail

PUBLIC_MIGRATIONS_DIR=${PUBLIC_MIGRATIONS_DIR:-backend/migrations-community}
SEED_PROFILE=community
OUTPUT_DIR=${PUBLIC_OUTPUT_DIR:-out-public}
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
FRONTEND_DIR=${FRONTEND_DIR:-"$ROOT_DIR/../hh-eap-simulator-community"}
cd "$ROOT_DIR"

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
cat > "$OUTPUT_DIR/config.env" <<EOF
PORT=8080
DB_PATH=./database/eap.db
DB_KEY=hh-eap-simulator-default-db-key-change-before-production
SEED_PROFILE=$SEED_PROFILE
JWT_SECRET=hh-eap-simulator-local-signing-secret-please-change
INITIAL_ADMIN_USERNAME=admin
INITIAL_ADMIN_PASSWORD=hh-eap-local-admin
FRONTEND_DIST_DIR=./frontend/dist
LOG_DIR=./logs
CORS_ALLOWED_ORIGINS=http://localhost:3000,http://127.0.0.1:3000
EOF
cp VERSION "$OUTPUT_DIR/" 2>/dev/null || true

cat > "$OUTPUT_DIR/README.txt" <<'EOF'
HH EAP Simulator binary distribution

This package contains a prebuilt backend binary and matching frontend assets.
Before first start, configure:
  JWT_SECRET                 required, at least 32 characters
  INITIAL_ADMIN_PASSWORD     required for new databases, at least 12 characters
  DB_KEY                     optional, but production should use a unique stable key
  SEED_PROFILE               fixed to community for this package
  PORT                       optional, defaults to 8080

Create config.env from config.example.env, or provide the same keys as
environment variables. Environment variables take precedence over config.env.
If DB_KEY is omitted or empty, the built-in local default key is used.

Example:
  cp config.example.env config.env
  ./eap-simulator
EOF

echo "Public release package prepared in $OUTPUT_DIR"
