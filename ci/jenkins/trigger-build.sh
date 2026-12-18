#!/bin/sh
set -eu

JENKINS_URL="${JENKINS_URL:-http://localhost:8085}"
JENKINS_USER="${JENKINS_USER:-admin}"
JENKINS_PASSWORD="${JENKINS_PASSWORD:-admin}"
JOB_NAME="${JOB_NAME:-secure-cicd-gitops-lab}"

COOKIE_FILE=$(mktemp)
trap 'rm -f "$COOKIE_FILE"' EXIT

CRUMB=$(curl -fsS -u "$JENKINS_USER:$JENKINS_PASSWORD" -c "$COOKIE_FILE" \
    "$JENKINS_URL/crumbIssuer/api/xml?xpath=concat(//crumbRequestField,\":\",//crumb)")

curl -fsS -u "$JENKINS_USER:$JENKINS_PASSWORD" -b "$COOKIE_FILE" \
    -H "$CRUMB" -X POST "$JENKINS_URL/job/$JOB_NAME/build"

echo "Triggered $JENKINS_URL/job/$JOB_NAME"
