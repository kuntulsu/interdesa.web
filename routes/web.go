package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/billing"
	"app/handlers/customermonitoring"
	"app/handlers/customers"
	"app/handlers/dashboard"
	"app/handlers/network"
	"app/handlers/receipts"
	"app/handlers/sessions"
	"app/handlers/subscriptions"
)

func Web(route *routing.Router, _ *config.Config) {
	route.Redirect("/", "/dashboard").Name("home")

	guests := route.Middleware(auth.RedirectIfAuthenticated{})
	guests.Get("/login", sessions.Create).Name("login")
	guests.Post("/login", sessions.Store).Name("login.store")

	app := route.Middleware(auth.Authenticate{})
	app.Post("/logout", sessions.Destroy).Name("logout")
	app.Get("/dashboard", dashboard.Show).Name("dashboard")
	app.Get("/customers", customers.Index).Name("customers.index")
	app.Get("/customers/create", customers.Create).Name("customers.create")
	app.Post("/customers", customers.Store).Name("customers.store")
	app.Get("/customers/{customer}", customers.Show).Name("customers.show")
	app.Get("/customers/{customer}/monitoring", customermonitoring.Show).Name("customers.monitoring.show")
	app.Get("/customers/{customer}/edit", customers.Edit).Name("customers.edit")
	app.Put("/customers/{customer}", customers.Update).Name("customers.update")
	app.Delete("/customers/{customer}", customers.Destroy).Name("customers.destroy")
	app.Post("/customers/{customer}/suspension", customers.ToggleSuspension).Name("customers.suspension.store")
	app.Get("/network", network.Index).Name("network.index")
	app.Post("/network/nodes", network.StoreNode).Name("network.nodes.store")
	app.Delete("/network/sfps/{sfp}", network.DestroySFP).Name("network.sfps.destroy")
	app.Delete("/network/odcs/{odc}", network.DestroyODC).Name("network.odcs.destroy")
	app.Delete("/network/odps/{odp}", network.DestroyODP).Name("network.odps.destroy")
	app.Post("/network/links", network.StoreLink).Name("network.links.store")
	app.Delete("/network/links/{link}", network.DeleteLink).Name("network.links.destroy")
	app.Get("/subscriptions", subscriptions.Index).Name("subscriptions.index")
	app.Post("/subscriptions", subscriptions.Store).Name("subscriptions.store")
	app.Put("/subscriptions/{subscription}", subscriptions.Update).Name("subscriptions.update")
	app.Delete("/subscriptions/{subscription}", subscriptions.Destroy).Name("subscriptions.destroy")
	app.Get("/billing", billing.Index).Name("billing.index")
	app.Post("/billing/generate", billing.Generate).Name("billing.generate")
	app.Get("/billing/invoices/{invoice}", billing.ShowInvoice).Name("billing.invoices.show")
	app.Post("/billing/invoices/{invoice}/receipts", billing.RecordPayment).Name("billing.invoices.receipts.store")
	app.Get("/billing/receipts/{receipt}", receipts.Show).Name("billing.receipts.show")

}
