package userapp

import (
	"log/slog"
	"net/http"
	"userapp/internal/userapp/dal"
	"userapp/internal/userapp/logic"
	"userapp/internal/userapp/restapi"

	_ "github.com/go-sql-driver/mysql"

	"github.com/jmoiron/sqlx"
)

func Run() {
	config, err := loadConfig()
	if err != nil {
		panic(err)
	}

	db, err := sqlx.Open("mysql", config.MySQLRUL)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	dataAccessLayer := dal.NewComponent(&dal.Dependencies{
		DB: db,
	})

	logicLayer := logic.NewComponent(&logic.Dependencies{
		UsersRepository: dataAccessLayer.MySQLUserRepository,
	})

	restAPI := restapi.NewComponent(&restapi.Dependencies{
		UserCRUD: logicLayer.UserCRUDImpl,
	})

	s := &http.Server{
		Addr:    config.ServerAddress,
		Handler: restAPI.RootRouter,
	}

	slog.Info("HTTP server listening", slog.String("address", config.ServerAddress))

	err = s.ListenAndServe()
	if err != nil {
		panic(err)
	}

	slog.Info("shutting down application")
	db.Close()
}
