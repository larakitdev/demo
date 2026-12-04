#!/bin/sh
# Starts the demo on this machine only, with its own database under .demo/.
set -e
cd "$(dirname "$0")"
mkdir -p .demo
go build -o .demo/demo .
cd .demo
[ -f .env ] || { echo "APP_KEY=base64:$(openssl rand -base64 32)" > .env; echo "DATABASE_URL=sqlite:demo.sqlite" >> .env; echo "APP_ENV=local" >> .env; }
export SERVER_HOST=127.0.0.1 SERVER_PORT="${PORT:-8765}"
touch demo.sqlite
./demo migrate
exec ./demo serve
