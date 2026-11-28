#!/bin/sh
# Copyright 2026 Simon Ostendorf
# SPDX-License-Identifier: Apache-2.0
#
# Open Archiver: the database migration, then the five processes of upstream's
# `pnpm docker-start:oss`, started directly with node, without pnpm,
# dotenv-cli or concurrently.
#
# The container lives as long as all five do. When one exits, the others get
# SIGTERM and the container exits, so Kubernetes restarts it; upstream's
# concurrently restarted crashed workers in place instead. SIGTERM and SIGINT
# are passed on to every process as SIGTERM.
#
# With arguments, runs them instead (no migration), for one-off commands.
set -eu

app=/app

log() {
  echo "open-archiver: $*" >&2
}

if [ "$#" -gt 0 ]; then
  exec "$@"
fi

heap_mb="${INDEXING_WORKER_MAX_OLD_SPACE_MB:-2048}"
case "$heap_mb" in
  '' | *[!0-9]*)
    log "INDEXING_WORKER_MAX_OLD_SPACE_MB must be a number of megabytes, got '$heap_mb'"
    exit 64
    ;;
esac

# `pnpm db:migrate`: the migrations folder is relative to the backend package.
log "running database migrations"
(cd "$app/packages/backend" && exec node dist/database/migrate.js)

# "<pid>:<name>" per process.
procs=""

# start <name> <directory> <command...>
start() {
  name="$1"
  dir="$2"
  shift 2
  # exec keeps the pid, so signals reach node itself.
  (cd "$dir" && exec "$@") &
  procs="$procs $!:$name"
  log "started $name (pid $!)"
}

# An exited child stays a zombie until it is waited for, and kill -0 still
# finds a zombie, so the state comes from /proc.
alive() {
  state=""
  read -r _ _ state _ 2>/dev/null <"/proc/$1/stat" || return 1
  [ "$state" != Z ]
}

stop_all() {
  for proc in $procs; do
    kill -TERM "${proc%%:*}" 2>/dev/null || true
  done
  for proc in $procs; do
    wait "${proc%%:*}" 2>/dev/null || true
  done
}

on_signal() {
  log "received $1, stopping all processes"
  stop_all
  exit "$2"
}

# Set before the children start: a trapped signal is reset to its default in
# them, an ignored one would stay ignored.
trap 'on_signal SIGTERM 143' TERM
trap 'on_signal SIGINT 130' INT

# The commands of `start:oss` and `start:workers` in upstream's package.json,
# each in the directory its pnpm script ran in.
start backend "$app" node apps/open-archiver/dist/index.js
start frontend "$app/packages/frontend" node build/index.js
start ingestion "$app" node packages/backend/dist/workers/ingestion.worker.js
start indexing "$app" node --max-old-space-size="$heap_mb" packages/backend/dist/workers/indexing.worker.js
start scheduler "$app" node packages/backend/dist/jobs/schedulers/sync-scheduler.js

while :; do
  for proc in $procs; do
    pid="${proc%%:*}"
    if ! alive "$pid"; then
      status=0
      wait "$pid" || status=$?
      log "${proc#*:} exited with status $status, stopping the others"
      stop_all
      # A long running process that ends is an error even with status 0.
      [ "$status" -ne 0 ] || status=1
      exit "$status"
    fi
  done
  # wait returns as soon as a trapped signal arrives, sleep alone would not.
  sleep 2 &
  wait "$!" || true
done
