package subscriptions

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Form struct {
	Name            string          `json:"name"`
	Price           numeric.Decimal `json:"price"`
	MikroTikProfile string          `json:"mikrotik_profile"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Price, rule.Required),
		rule.Field(&f.MikroTikProfile, rule.Max(255)),
	)
}

type Row struct {
	ID              int64           `json:"id"`
	Name            string          `json:"name"`
	Price           numeric.Decimal `json:"price"`
	MikroTikProfile string          `json:"mikrotik_profile"`
	CustomerCount   int64           `json:"customer_count"`
}

func Index(r *web.Request) *web.Response {
	rows, err := db.Select[Row](r, `SELECT s.id,s.name,s.price,s.mikrotik_profile,COUNT(c.id) AS customer_count FROM subscriptions s LEFT JOIN customers c ON c.subscription_id=s.id GROUP BY s.id ORDER BY s.name`)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Subscriptions/Index", inertia.Props{"subscriptions": rows, "form": Form{}})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	subscription := models.Subscription{Name: form.Name, Price: form.Price, MikroTikProfile: form.MikroTikProfile}
	if err := model.Create(r, &subscription); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "Subscription created.")
	return web.RedirectRoute("subscriptions.index")
}

func Update(r *web.Request) *web.Response {
	subscription, err := model.FromRoute[models.Subscription](r, "subscription")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &subscription, db.Values{"name": form.Name, "price": form.Price, "mikrotik_profile": form.MikroTikProfile}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "Subscription updated.")
	return web.RedirectRoute("subscriptions.index")
}

func Destroy(r *web.Request) *web.Response {
	subscription, err := model.FromRoute[models.Subscription](r, "subscription")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &subscription); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "Subscription removed.")
	return web.RedirectRoute("subscriptions.index")
}
