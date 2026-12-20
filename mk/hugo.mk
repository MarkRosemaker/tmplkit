.PHONY: hugo

# Rewrites hugo.gen.go from the Hugo internal/hugo/go.mod requires: move that require, then run this. It builds Hugo.
hugo:
	cd internal/hugo && go run . ../../hugo.gen.go
