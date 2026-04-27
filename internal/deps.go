// Package deps pins external dependencies so go mod tidy keeps them in go.mod.
// This file is not part of any runnable package — it uses a build constraint
// that never matches, so it never compiles into the binary.

//go:build tools

package deps

import (
	_ "github.com/go-chi/chi/v5"
	_ "github.com/go-playground/validator/v10"
	_ "github.com/google/uuid"
	_ "github.com/tidwall/rtree"
	_ "go.uber.org/zap"
)
