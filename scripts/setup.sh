#!/usr/bin/env bash
set -euo pipefail

# ============================================
# Backend Learning Repo - Local Setup Script
# ============================================

echo "=== Backend Learning Repo Setup ==="

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

check_command() {
    if command -v "$1" &> /dev/null; then
        echo -e "${GREEN}✓${NC} $1 found: $($1 --version 2>&1 | head -1)"
    else
        echo -e "${RED}✗${NC} $1 not found. Please install it."
        return 1
    fi
}

echo ""
echo "--- Checking prerequisites ---"

# Required tools
check_command go || true
check_command docker || true
check_command git || true

# Optional tools (will be needed later)
echo ""
echo "--- Optional tools (needed in later phases) ---"
check_command node || echo -e "${YELLOW}!${NC} Node.js needed for Phase 3 (notification-service)"
check_command terraform || echo -e "${YELLOW}!${NC} Terraform needed for Phase 4"
check_command kubectl || echo -e "${YELLOW}!${NC} kubectl needed for Phase 4"
check_command k6 || echo -e "${YELLOW}!${NC} k6 needed for Phase 6"

# Go tools
echo ""
echo "--- Installing Go tools ---"
if command -v go &> /dev/null; then
    echo "Installing sqlc..."
    go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest 2>/dev/null && echo -e "${GREEN}✓${NC} sqlc installed" || echo -e "${YELLOW}!${NC} sqlc install failed"

    echo "Installing golang-migrate..."
    go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest 2>/dev/null && echo -e "${GREEN}✓${NC} migrate installed" || echo -e "${YELLOW}!${NC} migrate install failed"

    echo "Installing golangci-lint..."
    go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest 2>/dev/null && echo -e "${GREEN}✓${NC} golangci-lint installed" || echo -e "${YELLOW}!${NC} golangci-lint install failed"
fi

# Docker services for Phase 1
echo ""
echo "--- Docker services (Phase 1) ---"
if command -v docker &> /dev/null; then
    echo "To start PostgreSQL for Phase 1:"
    echo "  docker run -d --name postgres \\"
    echo "    -e POSTGRES_USER=dev \\"
    echo "    -e POSTGRES_PASSWORD=devpass \\"
    echo "    -e POSTGRES_DB=ecommerce \\"
    echo "    -p 5432:5432 \\"
    echo "    postgres:17"
fi

echo ""
echo -e "${GREEN}=== Setup complete! ===${NC}"
echo "Start with: cd phase-1-foundations/01-go-fundamentals"
