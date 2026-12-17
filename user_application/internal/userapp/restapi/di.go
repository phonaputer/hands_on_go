package restapi

import (
	"net/http"
	"userapp/internal/userapp/logic"
)

type Component struct {
	GracefulServer *GracefulServer

	server *http.Server

	rootRouter http.Handler

	errorResponseAdapter *errorResponseAdapter

	usersController    *UsersController
	jsonUsersMapper    jsonUsersMapper
	jsonUsersValidator jsonUsersValidator
}

type Dependencies struct {
	UserCRUD          logic.UserCRUD
	HTTPServerAddress string
}

func NewComponent(d *Dependencies) *Component {
	var c Component

	c.jsonUsersMapper = newJSONUsersMapper()
	c.jsonUsersValidator = newJSONUsersValidator()

	c.usersController = NewUsersController(
		d.UserCRUD,
		c.jsonUsersMapper,
		c.jsonUsersValidator,
	)

	c.errorResponseAdapter = newErrorResponseAdapter()

	c.rootRouter = NewRootRouter(c.usersController, c.errorResponseAdapter)

	c.server = &http.Server{
		Addr:    d.HTTPServerAddress,
		Handler: c.rootRouter,
	}

	c.GracefulServer = newGracefulServer(c.server)

	return &c
}
