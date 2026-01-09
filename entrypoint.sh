#!/bin/sh

# Exit immediately if a command exits with a non-zero status.
set -e

echo "Starting application..."

# You can add migration commands here if you implement a CLI for migration
# Example: ./main migrate up

# Execute the main binary
exec "$@"