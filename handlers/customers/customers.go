package customers

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type Filters struct {
	Search string `json:"search"`
	Page   int    `json:"page"`
}

type CustomerRow struct {
	ID                int64   `json:"id"`
	Name              string  `json:"name"`
	Address           string  `json:"address"`
	Phone             string  `json:"phone"`
	RT                string  `json:"rt"`
	RW                string  `json:"rw"`
	SubscriptionName  *string `json:"subscription_name"`
	ManualSuspendedAt *string `json:"manual_suspended_at"`
	SuspendedAt       *string `json:"suspended_at"`
}

type SubscriptionOption struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type ODPOption struct {
	ID   int64  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

type Form struct {
	Nik            string   `json:"nik"`
	Name           string   `json:"name"`
	Address        string   `json:"address"`
	Phone          string   `json:"phone"`
	RT             string   `json:"rt"`
	RW             string   `json:"rw"`
	RadiusID       *int64   `json:"radius_id"`
	SubscriptionID *int64   `json:"subscription_id"`
	ODPID          *int64   `json:"odp_id"`
	ODPPort        *string  `json:"odp_port"`
	Latitude       *float64 `json:"latitude"`
	Longitude      *float64 `json:"longitude"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Nik, rule.Required, rule.Digits(16), model.Unique[models.Customer]()),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Address, rule.Required, rule.Max(2000)),
		rule.Field(&f.Phone, rule.Required, rule.Max(25)),
		rule.Field(&f.RT, rule.Required, rule.Digits(3)),
		rule.Field(&f.RW, rule.Required, rule.Digits(3)),
		rule.Field(&f.RadiusID, rule.Func(func(ctx context.Context, field validation.Field) error {
			if f.RadiusID == nil {
				return nil
			}
			exists, err := services.From(ctx).Monitoring.RadiusAccountExists(ctx, *f.RadiusID)
			if err != nil {
				return err
			}
			if !exists {
				return field.Fail("Select an existing RADIUS account.")
			}
			return nil
		})),
		rule.Field(&f.SubscriptionID, model.Exists[models.Subscription]()),
		rule.Field(&f.ODPID, model.Exists[models.ODP]()),
	)
}

func Index(r *web.Request) *web.Response {
	filters := Filters{Page: 1}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	if filters.Page < 1 {
		filters.Page = 1
	}
	search := strings.TrimSpace(filters.Search)
	const perPage = 15
	pattern := "%" + search + "%"

	customers, err := db.Select[CustomerRow](r, `
		SELECT c.id, c.name, c.address, c.phone, c.rt, c.rw,
			s.name AS subscription_name, c.manual_suspended_at, c.suspended_at
		FROM customers c
		LEFT JOIN subscriptions s ON s.id = c.subscription_id
		WHERE (? = '' OR c.name LIKE ? COLLATE NOCASE OR c.phone LIKE ? OR c.nik LIKE ?)
		ORDER BY c.name, c.id
		LIMIT ? OFFSET ?`, search, pattern, pattern, pattern, perPage, (filters.Page-1)*perPage)
	if err != nil {
		return web.Fail(err)
	}

	total, err := db.SelectOne[int64](r, `SELECT COUNT(*) FROM customers WHERE (? = '' OR name LIKE ? COLLATE NOCASE OR phone LIKE ? OR nik LIKE ?)`, search, pattern, pattern, pattern)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Customers/Index", inertia.Props{
		"customers": customers,
		"filters":   filters,
		"pagination": map[string]int64{
			"current_page": int64(filters.Page),
			"per_page":     perPage,
			"total":        total,
			"last_page":    max(int64(1), (total+perPage-1)/perPage),
		},
	})
}

func Create(r *web.Request) *web.Response {
	options, err := subscriptionOptions(r)
	if err != nil {
		return web.Fail(err)
	}

	radiusAccounts, radiusAccountsAvailable := radiusAccountOptions(r)
	odps, err := odpOptions(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Customers/Form", inertia.Props{
		"mode":                      "create",
		"customer":                  Form{RT: "001", RW: "001"},
		"subscriptions":             options,
		"radius_accounts":           radiusAccounts,
		"radius_accounts_available": radiusAccountsAvailable,
		"odps":                      odps,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if err := validateCustomerCoordinates(form.Latitude, form.Longitude); err != nil {
		return web.Fail(err)
	}

	customer := models.Customer{
		Nik:            form.Nik,
		Name:           form.Name,
		Address:        form.Address,
		Phone:          form.Phone,
		RT:             form.RT,
		RW:             form.RW,
		RadiusID:       form.RadiusID,
		SubscriptionID: form.SubscriptionID,
		ODPID:          form.ODPID,
		ODPPort:        form.ODPPort,
		Latitude:       form.Latitude,
		Longitude:      form.Longitude,
	}
	if err := model.Create(r, &customer); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Customer created.")

	return web.RedirectRoute("customers.show", "customer", customer.ID)
}

func Show(r *web.Request) *web.Response {
	customer, err := model.FromRoute[models.Customer](r, "customer")
	if err != nil {
		return web.Fail(err)
	}

	if customer.SubscriptionID != nil {
		subscription, err := model.Find[models.Subscription](r, *customer.SubscriptionID)
		if err != nil {
			return web.Fail(err)
		}
		customer.Subscription = &subscription
	}
	var connectionHistory []services.RadiusConnection
	connectionHistoryUnavailable := false
	if customer.RadiusID != nil {
		radiusContext := db.Connection(r, "radius")
		if radiusCheck, err := model.Related[models.RadiusCheck](&customer, "radius_check").First(radiusContext); err == nil {
			customer.RadiusCheck = &radiusCheck
			connectionHistory, err = services.From(r).Monitoring.RadiusConnectionHistory(r, radiusCheck.Username)
			if err != nil {
				slog.WarnContext(r, "Could not load customer RADIUS connection history", "customer_id", customer.ID, "error", err)
				connectionHistoryUnavailable = true
			}
		} else {
			slog.WarnContext(r, "Could not load customer RADIUS account", "customer_id", customer.ID, "error", err)
			connectionHistoryUnavailable = true
		}
	}

	invoices, err := db.Select[InvoiceRow](r, `
		SELECT i.id, i.invoice_number, i.billing_period, i.subscription_name, i.amount,
			COALESCE((SELECT SUM(r.amount) FROM receipts r WHERE r.invoice_id = i.id), 0) AS paid,
		i.due_at
		FROM invoices i WHERE i.customer_id = ? ORDER BY i.billing_period DESC, i.id DESC`, customer.ID)
	if err != nil {
		return web.Fail(err)
	}
	for index := range invoices {
		invoices[index].Balance = invoices[index].Amount.Sub(invoices[index].Paid)
	}

	return inertia.Render("Customers/Show", inertia.Props{
		"customer":                       customer,
		"invoices":                       invoices,
		"connection_history":             connectionHistory,
		"connection_history_unavailable": connectionHistoryUnavailable,
	})
}

type InvoiceRow struct {
	ID               int64           `json:"id"`
	InvoiceNumber    string          `json:"invoice_number"`
	BillingPeriod    string          `json:"billing_period"`
	SubscriptionName string          `json:"subscription_name"`
	Amount           numeric.Decimal `json:"amount"`
	Paid             numeric.Decimal `json:"paid"`
	Balance          numeric.Decimal `json:"balance"`
	DueAt            string          `json:"due_at"`
}

func Edit(r *web.Request) *web.Response {
	customer, err := model.FromRoute[models.Customer](r, "customer")
	if err != nil {
		return web.Fail(err)
	}

	options, err := subscriptionOptions(r)
	if err != nil {
		return web.Fail(err)
	}

	radiusAccounts, radiusAccountsAvailable := radiusAccountOptions(r)
	odps, err := odpOptions(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Customers/Form", inertia.Props{
		"mode":                      "edit",
		"customer":                  customer,
		"subscriptions":             options,
		"radius_accounts":           radiusAccounts,
		"radius_accounts_available": radiusAccountsAvailable,
		"odps":                      odps,
	})
}

func Update(r *web.Request) *web.Response {
	customer, err := model.FromRoute[models.Customer](r, "customer")
	if err != nil {
		return web.Fail(err)
	}

	form := UpdateForm{CustomerID: customer.ID}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}
	values := form.Form
	if err := validateCustomerCoordinates(values.Latitude, values.Longitude); err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &customer, db.Values{
		"nik":             values.Nik,
		"name":            values.Name,
		"address":         values.Address,
		"phone":           values.Phone,
		"rt":              values.RT,
		"rw":              values.RW,
		"radius_id":       values.RadiusID,
		"subscription_id": values.SubscriptionID,
		"odp_id":          values.ODPID,
		"odp_port":        values.ODPPort,
		"latitude":        values.Latitude,
		"longitude":       values.Longitude,
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Customer updated.")

	return web.RedirectRoute("customers.show", "customer", customer.ID)
}

type UpdateForm struct {
	Form
	CustomerID int64 `json:"-"`
}

func (f *UpdateForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Nik, rule.Required, rule.Digits(16), rule.Func(func(ctx context.Context, field validation.Field) error {
			count, err := db.SelectOne[int64](ctx, "SELECT COUNT(*) FROM customers WHERE nik = ? AND id <> ?", field.String(), f.CustomerID)
			if err != nil {
				return err
			}
			if count > 0 {
				return field.Fail("A customer with this NIK already exists.")
			}
			return nil
		})),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Address, rule.Required, rule.Max(2000)),
		rule.Field(&f.Phone, rule.Required, rule.Max(25)),
		rule.Field(&f.RT, rule.Required, rule.Digits(3)),
		rule.Field(&f.RW, rule.Required, rule.Digits(3)),
		rule.Field(&f.RadiusID, rule.Func(func(ctx context.Context, field validation.Field) error {
			if f.RadiusID == nil {
				return nil
			}
			exists, err := services.From(ctx).Monitoring.RadiusAccountExists(ctx, *f.RadiusID)
			if err != nil {
				return err
			}
			if !exists {
				return field.Fail("Select an existing RADIUS account.")
			}
			return nil
		})),
		rule.Field(&f.SubscriptionID, model.Exists[models.Subscription]()),
		rule.Field(&f.ODPID, model.Exists[models.ODP]()),
	)
}

func Destroy(r *web.Request) *web.Response {
	customer, err := model.FromRoute[models.Customer](r, "customer")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &customer); err != nil {
		return web.Fail(fmt.Errorf("customer cannot be removed while linked records exist: %w", err))
	}

	inertia.Flash(r, "status", "Customer removed.")

	return web.RedirectRoute("customers.index")
}

func ToggleSuspension(r *web.Request) *web.Response {
	customer, err := model.FromRoute[models.Customer](r, "customer")
	if err != nil {
		return web.Fail(err)
	}
	var suspendedAt any
	if customer.ManualSuspendedAt == nil {
		suspendedAt = date.Now(r)
	}
	if _, err := db.Exec(r, "UPDATE customers SET manual_suspended_at = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?", suspendedAt, customer.ID); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("customers.show", "customer", customer.ID)
}

func subscriptionOptions(r *web.Request) ([]SubscriptionOption, error) {
	options, err := db.Select[SubscriptionOption](r, "SELECT id, name FROM subscriptions ORDER BY name")
	return options, err
}

func radiusAccountOptions(r *web.Request) ([]models.RadiusCheck, bool) {
	accounts, err := services.From(r).Monitoring.RadiusAccounts(r)
	return accounts, err == nil
}

func odpOptions(r *web.Request) ([]ODPOption, error) {
	return db.Select[ODPOption](r, "SELECT id, code, name FROM odps ORDER BY code")
}

func validateCustomerCoordinates(latitude, longitude *float64) error {
	if (latitude == nil) != (longitude == nil) {
		return fmt.Errorf("latitude and longitude must both be provided")
	}
	if latitude != nil && (*latitude < -90 || *latitude > 90 || *longitude < -180 || *longitude > 180) {
		return fmt.Errorf("coordinates are outside valid latitude and longitude ranges")
	}
	return nil
}
