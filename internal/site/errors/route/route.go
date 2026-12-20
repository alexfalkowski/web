package route

import (
	"github.com/alexfalkowski/go-service/v3/net/http"
	"github.com/alexfalkowski/go-service/v3/net/http/mvc"
	"github.com/alexfalkowski/web/v2/internal/site/errors/controller"
	"github.com/alexfalkowski/web/v2/internal/site/errors/view"
	"github.com/alexfalkowski/web/v2/internal/site/meta"
)

// Register installs the global not-found handler on the MVC router.
func Register(server *mvc.Server, info *meta.Info) {
	view, partialView := view.NewNotFound(server)

	server.Error(http.StatusNotFound, controller.NewNotFound(info, view, partialView))
}
