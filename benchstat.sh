#!/bin/sh

# git cat-file -p foo:bench_a_main.txt > bench_a_main.txt

benchstat -format=csv bench_a_main.txt bench_b_branch.txt > benchstat_00.csv

tail -n+5 benchstat_00.csv \
| grep -v geomean \
> benchstat_05.csv

gocsv clean benchstat_05.csv \
| gocsv filter -exclude -c=2 -eq=bench_a_main.txt \
| gocsv select -c=1,2,4 \
> benchstat_10.csv

go run ./scripts/benchstat benchstat_10.csv > benchstat.html

echo 'done'
