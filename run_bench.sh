#!/bin/sh

go test ./cmd -bench=. -benchmem -benchtime=1x \
> bench_b_branch.txt
