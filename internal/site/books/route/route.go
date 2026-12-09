package route

import (
	"github.com/alexfalkowski/go-service/v3/net/http/mvc"
	"github.com/alexfalkowski/web/v2/internal/site/books/controller"
	"github.com/alexfalkowski/web/v2/internal/site/books/model"
	"github.com/alexfalkowski/web/v2/internal/site/books/repository"
	"github.com/alexfalkowski/web/v2/internal/site/books/view"
)

// Register installs the GET and PUT /books routes on the global MVC router.
func Register(server *mvc.Server, repo repository.Repository) {
	view, partialView := view.NewBooks(server)

	server.Get("/books", mvc.Action[model.Books]{Handle: controller.NewBooks(repo, view)}, mvc.WithRouteUnauthenticated())
	server.Put("/books", mvc.Action[model.Books]{Handle: controller.NewBooks(repo, partialView)}, mvc.WithRouteUnauthenticated())
}
