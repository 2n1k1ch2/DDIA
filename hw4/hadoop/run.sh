#!/bin/bash
set -e
mode=${1:-combiner}
case "$mode" in combiner|no-combiner) ;; *) echo 'use combiner or no-combiner' >&2; exit 1;; esac
mkdir -p /tmp/events-classes
javac -classpath "$(hadoop classpath)" -d /tmp/events-classes /work/Events.java
jar cf /tmp/events.jar -C /tmp/events-classes .
output="/results/${mode}-$(date +%s)"
hadoop jar /tmp/events.jar Events "$mode" "$output"
hdfs dfs -cat "$output/part-r-00000"
echo 'amount is in cents'
