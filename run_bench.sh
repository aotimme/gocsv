#!/bin/sh

go test ./cmd -bench=. -benchmem -benchtime=1x -count=10 \
> bench_b_branch.txt
