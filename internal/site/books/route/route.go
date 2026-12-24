package route

import (
	"github.com/alexfalkowski/go-service/v3/net/http"
	"github.com/alexfalkowski/go-service/v3/net/http/mvc"
	"github.com/alexfalkowski/web/v2/internal/site/books/controller"
	"github.com/alexfalkowski/web/v2/internal/site/books/model"
	"github.com/alexfalkowski/web/v2/internal/site/books/repository"
	"github.com/alexfalkowski/web/v2/internal/site/books/view"
)

// Register installs the GET and PUT /books routes on the global MVC router.
func Register(server *mvc.Server, repo repository.Repository) {
	view, partialView := view.NewBooks(server)
	action := mvc.Action[model.Books]{Handle: controller.NewBooks(repo, view, partialView)}

	server.Get("/books", action, mvc.WithRouteAuth(http.AuthNone))
	server.Put("/books", action, mvc.WithRouteAuth(http.AuthNone))
}
