package main

import (
	"echo/internal/core/config"
	"echo/internal/core/database"
	"echo/internal/core/graphql"
	"echo/internal/core/logger"
	"echo/internal/core/middleware"
	"echo/internal/core/server"
	"echo/internal/feature"
	"echo/internal/sql/store"
	"net/http"
)

func main() {
	cfg := config.LoadConfig()
	appLogger := logger.NewLogger()

	db, err := database.OpenSQLite(cfg.DBPath)
	if err != nil {
		appLogger.Fatal("Failed To Connect To Database", err)
	}
	defer db.Close()

	mw := middleware.New(appLogger)
	store := store.New(db)
	repos := feature.NewRegistryRepository(store)
	uc := feature.NewRegistryUseCase(repos, &appLogger)
	gql := graphql.NewGraphQLHandler(uc)
	srv := server.NewServer()

	srv.AddRoutes(func(mux *http.ServeMux) {
		mux.HandleFunc("/api/v1/health", func(w http.ResponseWriter, r *http.Request) {
			// time.Sleep(7 * time.Second)
			w.Write([]byte("Action Complete"))
		})
		mux.Handle("/query", gql)
	})

	stack := mw.StackMiddleware(
		mw.RecoverMiddleware(),
		mw.LogMiddleware(),
	)
	srv.AddMiddleware(stack)

	appLogger.Info("Server Starting On Port " + cfg.Port)
	if err := srv.Run(cfg.Port); err != nil {
		appLogger.Fatal("Server Stopped Unexpectedly", err)
	}

	appLogger.Info("Server Exited Properly")
}
