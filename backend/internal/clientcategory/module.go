// Package clientcategory manages the categories that group clients into folders in the app list of the users
package clientcategory

import (
	"net/http"

	"github.com/go-fuego/fuego/option"
	"gorm.io/gorm"

	"github.com/pocket-id/pocket-id/backend/internal/authz"
	"github.com/pocket-id/pocket-id/backend/internal/httpserver"
)

type Dependencies struct {
	DB *gorm.DB
}

type Module struct {
	handler *handler
}

func New(deps Dependencies) *Module {
	return &Module{handler: &handler{service: newService(deps.DB)}}
}

// RegisterRoutes mounts the admin endpoints, which need the same scopes as the clients the categories contain
func (m *Module) RegisterRoutes(r *authz.Router) {
	categories := r.Group("/admin/client-categories")
	categories.GET("", authz.ClientsRead, httpserver.JSON(http.StatusOK, m.handler.list),
		option.Summary("List client categories"),
		option.Description("Get every client category with its clients, in the order users see them"),
		option.Tags("Client Categories"),
	)
	categories.POST("", authz.ClientsWrite, httpserver.BodyJSON(http.StatusCreated, m.handler.create),
		option.Summary("Create a client category"),
		option.Description("Create a client category at the end of the list, and move the given clients into it"),
		option.Tags("Client Categories"),
	)
	categories.PUT("/order", authz.ClientsWrite, httpserver.BodyNoContent(m.handler.reorder),
		option.Summary("Reorder the client categories"),
		option.Description("Put the client categories in the order of the given IDs"),
		option.Tags("Client Categories"),
	)
	updateDocs := option.Group(
		option.Summary("Update a client category"),
		option.Description("Update a client category, where PATCH changes only the fields in the body and the clients stay as they are without clientIds"),
		option.Tags("Client Categories"),
		option.Path("id", "Client category ID"),
	)
	categories.PUT("/:id", authz.ClientsWrite, httpserver.UpdateJSON(m.handler.update), updateDocs)
	categories.PATCH("/:id", authz.ClientsWrite, httpserver.UpdateJSON(m.handler.update), updateDocs)
	categories.DELETE("/:id", authz.ClientsWrite, httpserver.NoContent(m.handler.delete),
		option.Summary("Delete a client category"),
		option.Description("Delete a client category, whose clients stay without a category"),
		option.Tags("Client Categories"),
		option.Path("id", "Client category ID"),
	)
}
