#!/bin/sh
# Runs as postgres in the Compose backup service.
set -eu
set -o pipefail
umask 077
export TZ=UTC
if [ "${1:-}" != once ]; then
    while :; do
        delay=900
        if ! sh "$0" once; then
            echo 'Backup unavailable or verification failed. Will retry.' >&2
            delay=60
        fi
        sleep "$delay" &
        wait $!
    done
fi
root=${BACKUP_DIR:-/var/lib/postgresql/data/orin-backups}
mkdir -p "$root"
cd "$root"
day=$(date +%F)
week=$(date +%G-W%V)
archive="daily-$day.dump"
# Wait for migrations and rerun after database replacement, even on the same day.
[ "$(psql -XAtqc "SELECT to_regclass('public.backup_status') IS NOT NULL")" = t ] || exit 1
if [ -f "$archive" ] && [ "$(psql -XAtqc "SELECT (verified_at AT TIME ZONE 'UTC')::date FROM backup_status")" = "$day" ]; then exit 0; fi
scratch=$(mktemp -d /tmp/orin-check.XXXXXXXX)
trap 'pg_ctl -D "$scratch/pg" -m immediate stop >/dev/null 2>&1 || true; rm -rf "$scratch"; rm -f ".partial-$$"' EXIT
pg_dump --format=custom --no-owner --no-acl --file=".partial-$$"
# Count COPY records in the snapshot itself so concurrent reviews cannot skew the check.
pg_restore --data-only -f - ".partial-$$" | awk '
  /^COPY public\.(decks|notes|cards|review_logs) / {table=$2; rows[table]=0; next}
  /^\\\.$/ {table="";next}
  table!="" {rows[table]++}
  END {for(t in rows) print t,rows[t]}' | sort > "$scratch/expected"
[ "$(wc -l < "$scratch/expected")" -eq 4 ]
(
    unset PGHOSTADDR PGPASSWORD
    export PGUSER=postgres PGDATABASE=postgres PGHOST="$scratch" PGPORT=55431
    initdb -D "$scratch/pg" -A trust --no-sync -U postgres >/dev/null
    pg_ctl -D "$scratch/pg" -l "$scratch/log" -o "-F -h '' -k $scratch -p 55431" -w start >/dev/null
    pg_restore --no-owner --no-acl --exit-on-error -d postgres ".partial-$$"
    for table in decks notes cards review_logs; do
        psql -XAtq -v ON_ERROR_STOP=1 -c "SELECT 'public.$table ' || count(*) FROM public.$table"
    done | sort > "$scratch/actual"
    cmp "$scratch/expected" "$scratch/actual"
)
mv ".partial-$$" "$archive"
if [ ! -f "weekly-$week.dump" ]; then ln "$archive" "weekly-$week.dump"; fi
# Only prune timestamped snapshots after a successful restore.
for pattern in 'daily-????-??-??.dump' 'weekly-????-W??.dump'; do
    case "$pattern" in daily*) keep=7;; *) keep=4;; esac
    printf '%s\n' $pattern | sort -r | tail -n "+$((keep+1))" | while read -r old; do rm -f -- "$old"; done
done
psql -Xq -v ON_ERROR_STOP=1 -c "INSERT INTO backup_status(verified_at) VALUES(now()) ON CONFLICT(singleton) DO UPDATE SET verified_at=excluded.verified_at"
echo "Verified $archive"
