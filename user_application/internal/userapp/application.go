package userapp

import (
	"log/slog"
	"userapp/internal/userapp/dal"
	"userapp/internal/userapp/logic"
	"userapp/internal/userapp/restapi"

	_ "github.com/go-sql-driver/mysql"

	"github.com/jmoiron/sqlx"
)

func Run() {
	// 1. Load config
	config, err := loadConfig()
	if err != nil {
		panic(err)
	}

	// 2. Setup the application

	db, err := sqlx.Open("mysql", config.MySQLURL)
	if err != nil {
		panic(err)
	}

	dataAccessLayer := dal.NewComponent(&dal.Dependencies{
		DB: db,
	})

	logicLayer := logic.NewComponent(&logic.Dependencies{
		UsersRepository: dataAccessLayer.MySQLUserRepository,
	})

	restAPI := restapi.NewComponent(&restapi.Dependencies{
		UserCRUD:          logicLayer.UserCRUDImpl,
		HTTPServerAddress: config.ServerAddress,
	})

	// 3. Run the application
	restAPI.GracefulServer.ListenAndServe()

	// 4. Tear down the application

	slog.Info("Shutting down application")
	db.Close()
}
