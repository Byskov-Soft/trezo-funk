#!/bin/bash

# validate-tests.sh - Ensure Go tests are prefixed with TestUnit or TestInt
# Excludes e2e-tests directory.

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR/.."

GREEN='\033[0;32m'
RED='\033[0;31m'
NC='\033[0m'

echo
echo "Validating test names (excluding e2e-tests)..."
invalid=0

while IFS= read -r file; do
  # Find test functions that do not start with TestUnit or TestInt (allow TestMain)
  if matches=$(grep -nP '^\s*func\s+Test(?!Unit|Int|Main)[A-Za-z0-9_]*\s*\(' "$file" || true); then
    if [ -n "$matches" ]; then
      echo "Invalid test names in ${file}:"
      echo "$matches"
      invalid=1
    fi
  fi
done < <(find . -path "./e2e-tests" -prune -o -name "*_test.go" -print)


if [ $invalid -ne 0 ]; then
  echo
  echo -e "${RED}✗ Some tests were not prefixed with TestUnit or TestInt.${NC}"
else
  echo -e "${GREEN}✓ All test names are valid${NC}"
fi

echo

