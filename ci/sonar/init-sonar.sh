#!/bin/sh
set -eu

SONAR_URL="${SONAR_URL:-http://sonarqube:9000}"
SONAR_ADMIN_USER="${SONAR_ADMIN_USER:-admin}"
SONAR_ADMIN_PASSWORD="${SONAR_ADMIN_PASSWORD:-SonarLocal123!}"
TOKEN_FILE="/token/sonar_token"

DEFAULT_AUTH=$(mktemp)
NEW_AUTH=$(mktemp)
trap 'rm -f "$DEFAULT_AUTH" "$NEW_AUTH"' EXIT

printf 'user = "%s:%s"\n' "$SONAR_ADMIN_USER" "admin" > "$DEFAULT_AUTH"
printf 'user = "%s:%s"\n' "$SONAR_ADMIN_USER" "$SONAR_ADMIN_PASSWORD" > "$NEW_AUTH"
chmod 600 "$DEFAULT_AUTH" "$NEW_AUTH"

echo "Waiting for SonarQube at $SONAR_URL ..."
until curl -fsS "$SONAR_URL/api/system/status" 2>/dev/null | grep -q '"status":"UP"'; do
    sleep 5
done

# SonarQube's default password is admin; change it once.
if curl -fsS -K "$DEFAULT_AUTH" "$SONAR_URL/api/users/current" >/dev/null 2>&1; then
    curl -fsS -K "$DEFAULT_AUTH" -X POST "$SONAR_URL/api/users/change_password" \
        --data-urlencode "login=$SONAR_ADMIN_USER" \
        --data-urlencode "previousPassword=admin" \
        --data-urlencode "password=$SONAR_ADMIN_PASSWORD" >/dev/null
    echo "Changed SonarQube admin password."
fi

TOKEN_NAME="jenkins-$(date +%s)"
TOKEN=$(curl -fsS -K "$NEW_AUTH" -X POST "$SONAR_URL/api/user_tokens/generate" \
    --data-urlencode "name=$TOKEN_NAME" \
    | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')

if [ -z "$TOKEN" ]; then
    echo "Failed to generate SonarQube token" >&2
    exit 1
fi

printf '%s' "$TOKEN" > "$TOKEN_FILE"
echo "SonarQube token written to $TOKEN_FILE"
