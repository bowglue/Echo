package graphql

import (
	"net/http"

	"echo/internal/feature"
	"echo/internal/graph/generated" // Where the generated code lives
	"echo/internal/graph/resolvers" // Where your resolvers live

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
)

// NewGraphQLHandler wraps the GQL server so we can use it in our mux
func NewGraphQLHandler(registryUseCase *feature.RegistryUseCase) http.Handler {
	// We pass the DB into the resolver so GraphQL can talk to SQLite
	config := generated.Config{
		Resolvers: &resolvers.Resolver{RegistryUseCase: registryUseCase},
	}

	srv := handler.NewDefaultServer(generated.NewExecutableSchema(config))
	return srv
}

// NewPlaygroundHandler provides the web interface to test queries
func NewPlaygroundHandler() http.Handler {
	return playground.Handler("GraphQL playground", "/query")
}
