#!/bin/bash
set -e
mkdir -p /data/namenode
if [ ! -f /data/namenode/current/VERSION ]; then hdfs namenode -format -nonInteractive; fi
exec hdfs namenode
