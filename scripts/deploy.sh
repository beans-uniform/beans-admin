#!/bin/bash

# RBAC Database Deployment Script
# This script initializes the database schema and seeds initial data

set -e  # Exit on error

# Color codes for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Default configuration
DB_HOST="${DB_HOST:-localhost}"
DB_PORT="${DB_PORT:-5432}"
DB_NAME="${DB_NAME:-tx_admin}"
DB_USER="${DB_USER:-postgres}"
DB_PASSWORD="${DB_PASSWORD:-}"

# Script directory
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

# Function to print colored messages
print_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Function to check if PostgreSQL is accessible
check_postgres() {
    print_info "Checking PostgreSQL connection..."
    
    if [ -z "$DB_PASSWORD" ]; then
        PGPASSWORD="" psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d postgres -c "SELECT 1;" > /dev/null 2>&1
    else
        PGPASSWORD="$DB_PASSWORD" psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d postgres -c "SELECT 1;" > /dev/null 2>&1
    fi
    
    if [ $? -eq 0 ]; then
        print_info "PostgreSQL connection successful"
        return 0
    else
        print_error "Cannot connect to PostgreSQL"
        return 1
    fi
}

# Function to create database if not exists
create_database() {
    print_info "Checking if database '$DB_NAME' exists..."
    
    if [ -z "$DB_PASSWORD" ]; then
        DB_EXISTS=$(PGPASSWORD="" psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d postgres -tAc "SELECT 1 FROM pg_database WHERE datname='$DB_NAME'")
    else
        DB_EXISTS=$(PGPASSWORD="$DB_PASSWORD" psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d postgres -tAc "SELECT 1 FROM pg_database WHERE datname='$DB_NAME'")
    fi
    
    if [ "$DB_EXISTS" = "1" ]; then
        print_warn "Database '$DB_NAME' already exists"
    else
        print_info "Creating database '$DB_NAME'..."
        if [ -z "$DB_PASSWORD" ]; then
            PGPASSWORD="" psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d postgres -c "CREATE DATABASE $DB_NAME;"
        else
            PGPASSWORD="$DB_PASSWORD" psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d postgres -c "CREATE DATABASE $DB_NAME;"
        fi
        print_info "Database created successfully"
    fi
}

# Function to run SQL file
run_sql_file() {
    local sql_file=$1
    local description=$2
    
    print_info "$description"
    
    if [ ! -f "$sql_file" ]; then
        print_error "SQL file not found: $sql_file"
        return 1
    fi
    
    if [ -z "$DB_PASSWORD" ]; then
        PGPASSWORD="" psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -f "$sql_file"
    else
        PGPASSWORD="$DB_PASSWORD" psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -f "$sql_file"
    fi
    
    if [ $? -eq 0 ]; then
        print_info "$description - Completed"
        return 0
    else
        print_error "$description - Failed"
        return 1
    fi
}

# Function to display usage
usage() {
    cat << EOF
Usage: $0 [OPTIONS]

Deploy RBAC database schema and seed data.

OPTIONS:
    -h, --host HOST         Database host (default: localhost)
    -p, --port PORT         Database port (default: 5432)
    -d, --database NAME     Database name (default: tx_admin)
    -u, --user USER         Database user (default: postgres)
    -w, --password PASS     Database password
    --init-only            Only initialize schema, skip seed data
    --seed-only            Only seed data, skip schema initialization
    --drop                 Drop existing database before creating
    --help                 Display this help message

ENVIRONMENT VARIABLES:
    DB_HOST                Database host
    DB_PORT                Database port
    DB_NAME                Database name
    DB_USER                Database user
    DB_PASSWORD            Database password

EXAMPLES:
    # Deploy with default settings
    $0

    # Deploy to remote database
    $0 -h db.example.com -u admin -w password123 -d production_db

    # Only initialize schema
    $0 --init-only

    # Use environment variables
    export DB_HOST=localhost
    export DB_NAME=my_db
    export DB_PASSWORD=secret
    $0

EOF
}

# Parse command line arguments
INIT_ONLY=false
SEED_ONLY=false
DROP_DB=false

while [[ $# -gt 0 ]]; do
    case $1 in
        -h|--host)
            DB_HOST="$2"
            shift 2
            ;;
        -p|--port)
            DB_PORT="$2"
            shift 2
            ;;
        -d|--database)
            DB_NAME="$2"
            shift 2
            ;;
        -u|--user)
            DB_USER="$2"
            shift 2
            ;;
        -w|--password)
            DB_PASSWORD="$2"
            shift 2
            ;;
        --init-only)
            INIT_ONLY=true
            shift
            ;;
        --seed-only)
            SEED_ONLY=true
            shift
            ;;
        --drop)
            DROP_DB=true
            shift
            ;;
        --help)
            usage
            exit 0
            ;;
        *)
            print_error "Unknown option: $1"
            usage
            exit 1
            ;;
    esac
done

# Main deployment process
main() {
    print_info "=========================================="
    print_info "RBAC Database Deployment"
    print_info "=========================================="
    print_info "Host: $DB_HOST:$DB_PORT"
    print_info "Database: $DB_NAME"
    print_info "User: $DB_USER"
    print_info "=========================================="
    
    # Check PostgreSQL connection
    if ! check_postgres; then
        print_error "Deployment failed: Cannot connect to PostgreSQL"
        exit 1
    fi
    
    # Drop database if requested
    if [ "$DROP_DB" = true ]; then
        print_warn "Dropping database '$DB_NAME'..."
        if [ -z "$DB_PASSWORD" ]; then
            PGPASSWORD="" psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d postgres -c "DROP DATABASE IF EXISTS $DB_NAME;"
        else
            PGPASSWORD="$DB_PASSWORD" psql -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d postgres -c "DROP DATABASE IF EXISTS $DB_NAME;"
        fi
        print_info "Database dropped"
    fi
    
    # Create database
    create_database
    
    # Initialize schema
    if [ "$SEED_ONLY" = false ]; then
        if ! run_sql_file "$SCRIPT_DIR/init.sql" "Initializing database schema..."; then
            print_error "Schema initialization failed"
            exit 1
        fi
    fi
    
    # Seed data
    if [ "$INIT_ONLY" = false ]; then
        if ! run_sql_file "$SCRIPT_DIR/seed.sql" "Seeding initial data..."; then
            print_error "Data seeding failed"
            exit 1
        fi
    fi
    
    print_info "=========================================="
    print_info "Deployment completed successfully!"
    print_info "=========================================="
    print_info ""
    print_info "Default accounts created:"
    print_info "  Username: admin    | Role: super_admin | Password: admin123"
    print_info "  Username: manager  | Role: manager     | Password: admin123"
    print_info "  Username: user     | Role: user        | Password: admin123"
    print_info ""
    print_warn "⚠️  IMPORTANT: Please change default passwords in production!"
    print_info ""
}

# Run main function
main

