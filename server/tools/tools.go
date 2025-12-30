//go:build tools

package tools

import (
	_ "github.com/99designs/gqlgen/api"
	_ "github.com/99designs/gqlgen/codegen"
	_ "github.com/99designs/gqlgen/graphql/introspection"
	_ "github.com/urfave/cli/v3"
)
