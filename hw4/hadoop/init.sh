#!/bin/bash
set -eo pipefail
until hdfs dfsadmin -safemode get 2>/dev/null | grep -q 'OFF'; do sleep 5; done
if hdfs dfs -test -e /events/events.csv; then echo 'Input already present'; exit 0; fi
hdfs dfs -mkdir -p /events
# Fixed-width deterministic CSV, >200 MiB; includes deliberate malformed rows.
awk 'BEGIN { for (i=1;i<=4500000;i++) { if (i%1000000==0) print "malformed"; else printf "%010d,user-%06d,%s,2026-11-28T12:00:00Z,%d.%02d\n", i, i%100000, (i%2 ? "view" : "purchase"), i%1000, i%100 } }' | hdfs dfs -put - /events/events.csv.tmp
hdfs dfs -mv /events/events.csv.tmp /events/events.csv
hdfs dfs -ls -h /events/events.csv
