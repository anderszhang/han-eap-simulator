#!/bin/bash
set -euo pipefail

DESTINATION=${1:-../hh-eap-simulator-community}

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

(cd "$DESTINATION" && git init -b main && git add . && git commit -m "Initial public frontend release")

echo "Created public frontend repository at $DESTINATION"
