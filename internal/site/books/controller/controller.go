package controller

import (
	"github.com/alexfalkowski/go-service/v4/context"
	"github.com/alexfalkowski/go-service/v4/net/http/mvc"
	"github.com/alexfalkowski/web/v2/internal/site/books/model"
	"github.com/alexfalkowski/web/v2/internal/site/books/repository"
)

// NewBooks returns an MVC controller that loads the books model from the
// repository. PUT requests use the partial view and other requests use the full view.
func NewBooks(repo repository.Repository, view, partialView *mvc.View) mvc.Controller[model.Books] {
	return func(ctx context.Context) (*mvc.View, *model.Books, error) {
		model := repo.GetBooks()
		if mvc.IsPut(ctx) {
			return partialView, model, nil
		}

		return view, model, nil
	}
}
