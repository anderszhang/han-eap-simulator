#!/bin/bash
set -euo pipefail

DESTINATION=${1:-../eap-simulator-community}

if [ -e "$DESTINATION" ]; then
    echo "Destination already exists: $DESTINATION"
    exit 1
fi

mkdir -p "$DESTINATION"
tar -C frontend \
    --exclude='./node_modules' \
    --exclude='./dist' \
    --exclude='./public/checklist_template.xlsm' \
    --exclude='./src/AGENTS.md' \
    -cf - . | tar -C "$DESTINATION" -xf -

cat > "$DESTINATION/NOTICE.md" <<'EOF'
# Distribution Notice

This repository contains the public frontend source for EAP Simulator.

- Backend source code is not included.
- Prebuilt backend binaries may be distributed separately through releases.
- Internal seed datasets and checklist templates are not included.
EOF

(cd "$DESTINATION" && git init -b main && git add . && git commit -m "Initial public frontend release")

echo "Created public frontend repository at $DESTINATION"
