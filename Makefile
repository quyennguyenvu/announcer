.PHONY: run test

# Sourced by the shell, not Make's include, which would cut BREAKFAST_LINK at its #gid fragment.
run:
	set -a && . ./.env && set +a && go run . cronjob breakfast

test:
	go test ./...
