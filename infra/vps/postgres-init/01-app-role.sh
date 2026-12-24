#!/bin/sh
# Creates the role the API serves as, with the password from the server's env file. Runs once, on an empty volume.
set -eu
psql -v ON_ERROR_STOP=1 -v app_password="$APP_DB_PASSWORD" -U "$POSTGRES_USER" -d "$POSTGRES_DB" <<'SQL'
CREATE ROLE spilno_app NOLOGIN NOBYPASSRLS;
CREATE ROLE spilno_app_login LOGIN PASSWORD :'app_password' NOBYPASSRLS IN ROLE spilno_app;
SQL
