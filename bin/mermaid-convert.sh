#!/bin/bash

# mermaid-convert.sh - Convert Mermaid diagram files (.mmd) to SVG
# This script finds all .mmd files in docs/dev/diagrams and converts them to SVG

set -euo pipefail

# Get the directory where this script is located
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Command
MMDC_ARGS="-t dark -b transparent"

# Main execution
main() {
    DIAGRAMS_DIR="$PROJECT_ROOT/docs/dev"
    
    # Check if mmdc is available
    if ! command -v mmdc &> /dev/null; then
        echo -e "${RED}✗ Error: mmdc command not found${NC}"
        echo -e "${YELLOW}Please install @mermaid-js/mermaid-cli: npm install -g @mermaid-js/mermaid-cli${NC}"
        exit 1
    fi
    
    # Check if diagrams directory exists
    if [ ! -d "$DIAGRAMS_DIR" ]; then
        echo -e "${RED}✗ Error: Diagrams directory not found: $DIAGRAMS_DIR${NC}"
        exit 1
    fi
    
    echo -e "${BLUE}Converting Mermaid diagrams to SVG...${NC}"
    echo -e "${YELLOW}Source directory: $DIAGRAMS_DIR${NC}"
    echo ""
    
    # Find all .mmd files and convert them
    CONVERTED=0
    FAILED=0
    
    while IFS= read -r -d '' mmd_file; do
        # Get the base name without extension
        base_name="${mmd_file%.mmd}"
        svg_file="${base_name}.svg"
        
        echo -e "${BLUE}Converting: $(basename "$mmd_file")${NC}"
        
        if mmdc -i "$mmd_file" -o "$svg_file" $MMDC_ARGS; then
            echo -e "${GREEN}✓ Created: $(basename "$svg_file")${NC}"
            CONVERTED=$((CONVERTED + 1))
        else
            echo -e "${RED}✗ Failed to convert: $(basename "$mmd_file")${NC}"
            FAILED=$((FAILED + 1))
        fi
        echo ""
    done < <(find "$DIAGRAMS_DIR" -name "*.mmd" -type f -print0)
    
    # Summary
    echo -e "${BLUE}Conversion complete${NC}"
    echo -e "${GREEN}✓ Converted: $CONVERTED${NC}"
    if [ $FAILED -gt 0 ]; then
        echo -e "${RED}✗ Failed: $FAILED${NC}"
        exit 1
    fi
}

# Run main function
main "$@"

