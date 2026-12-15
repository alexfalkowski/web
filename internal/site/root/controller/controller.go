package controller

import (
	"github.com/alexfalkowski/go-service/v3/context"
	"github.com/alexfalkowski/go-service/v3/net/http/mvc"
	"github.com/alexfalkowski/web/v2/internal/site/meta"
	"github.com/alexfalkowski/web/v2/internal/site/root/model"
)

// NewRoot returns an MVC controller that renders the root model with shared site
// metadata. PUT requests use the partial view and other requests use the full view.
func NewRoot(info *meta.Info, view, partialView *mvc.View) mvc.Controller[model.Root] {
	return func(ctx context.Context) (*mvc.View, *model.Root, error) {
		root := &model.Root{
			Info: info,
			Page: meta.Page{
				Title:       "root.title",
				Description: "root.description",
			},
		}
		if mvc.IsPut(ctx) {
			return partialView, root, nil
		}

		return view, root, nil
	}
}
