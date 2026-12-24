package route

import (
	"github.com/alexfalkowski/go-service/v3/net/http"
	"github.com/alexfalkowski/go-service/v3/net/http/mvc"
	"github.com/alexfalkowski/web/v2/internal/site/meta"
	"github.com/alexfalkowski/web/v2/internal/site/root/controller"
	"github.com/alexfalkowski/web/v2/internal/site/root/model"
	"github.com/alexfalkowski/web/v2/internal/site/root/view"
)

// Register installs the GET and PUT root routes on the global MVC router.
func Register(server *mvc.Server, info *meta.Info) {
	view, partialView := view.NewRoot(server)
	action := mvc.Action[model.Root]{Handle: controller.NewRoot(info, view, partialView)}

	server.Get("/{$}", action, mvc.WithRouteAuth(http.AuthNone))
	server.Put("/{$}", action, mvc.WithRouteAuth(http.AuthNone))
}
