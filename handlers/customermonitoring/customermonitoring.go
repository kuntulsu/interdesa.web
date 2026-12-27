package customermonitoring

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

func Show(r *web.Request) *web.Response {
	customer, err := model.FromRoute[models.Customer](r, "customer")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(services.From(r).Monitoring.Customer(r, &customer))
}
