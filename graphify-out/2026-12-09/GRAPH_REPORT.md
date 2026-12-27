# Graph Report - go  (2026-12-03)

## Corpus Check
- 156 files · ~35,022 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 9 file(s) not represented in the graph (top: (none) 5, .toml 1, .example 1)

## Summary
- 627 nodes · 1414 edges · 44 communities (32 shown, 12 thin omitted)
- Extraction: 100% EXTRACTED · 0% INFERRED · 0% AMBIGUOUS · INFERRED: 4 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Community Hubs (Navigation)
- customers.go
- Billing/Index.svelte
- utils.ts
- bits-ui
- package.json
- devDependencies
- alert.svelte
- go_pkg_go_laravel_com
- components.json
- compilerOptions
- Customers/Index.svelte
- scripts
- showcase-coverage.test.mjs
- dependencies
- context.Context
- color-pair.svelte
- app.go
- field-separator.svelte
- interface
- vite.config.ts
- utils.ts
- docs-path.sh
- app
- billing.go
- Subscriptions/Index.svelte
- go.laravel.com/config.Env
- subscriptions.go
- Inspire
- Invoices/Show.svelte
- Monitoring
- app.go
- go_pkg_go_laravel_com
- Customers/Show.svelte
- AppLayout.svelte
- .routerInterfaceCounters
- button/index.ts
- .Customer
- Form.svelte
- listeners/example.go
- go.laravel.com/config.Config

## God Nodes (most connected - your core abstractions)
1. `svelte` - 50 edges
2. `Monitoring` - 47 edges
3. `WithElementRef` - 41 edges
4. `bits-ui` - 24 edges
5. `Invoice` - 14 edges
6. `User` - 14 edges
7. `@inertiajs/svelte` - 14 edges
8. `compilerOptions` - 14 edges
9. `Receipt` - 13 edges
10. `Subscription` - 13 edges

## Surprising Connections (you probably didn't know these)
- `Generate()` --calls--> `GenerateMonthlyInvoices()`  [EXTRACTED]
  handlers/billing/billing.go → services/monthly_invoice_generator.go
- `Unverified()` --references--> `User`  [EXTRACTED]
  database/factories/user.go → models/user.go
- `HandleExample()` --references--> `ExampleEvent`  [EXTRACTED]
  listeners/example.go → events/example.go
- `share()` --calls--> `CurrentUser()`  [EXTRACTED]
  bootstrap/app.go → models/user.go
- `RecordPayment()` --calls--> `CurrentUser()`  [EXTRACTED]
  handlers/billing/billing.go → models/user.go

## Import Cycles
- None detected.

## Communities (44 total, 12 thin omitted)

### Community 0 - "customers.go"
Cohesion: 0.09
Nodes (37): share(), CustomerRow, Filters, Form, SubscriptionOption, UpdateForm, Generate(), Index() (+29 more)

### Community 1 - "Billing/Index.svelte"
Cohesion: 0.16
Nodes (9): generateForm, { invoices, filters, stats, status }, searchForm, { receipt }, cards, Metrics, { metrics }, shortcuts (+1 more)

### Community 2 - "utils.ts"
Cohesion: 0.08
Nodes (30): {
		rows,
		states = ["default", "hover", "focus", "active", "disabled"],
		render,
		class: className,
	}, svelte, {
		ref = $bindable(null),
		class: className,
		children,
		...restProps
	}, {
		ref = $bindable(null),
		class: className,
		children,
		...restProps
	}, {
		ref = $bindable(null),
		class: className,
		children,
		...restProps
	}, {
		ref = $bindable(null),
		class: className,
		children,
		...restProps
	}, {
		ref = $bindable(null),
		class: className,
		children,
		...restProps
	}, {
		ref = $bindable(null),
		class: className,
		children,
		...restProps
	} (+22 more)

### Community 3 - "bits-ui"
Cohesion: 0.09
Nodes (24): bits-ui, @lucide/svelte, {
		ref = $bindable(null),
		type = "button",
		...restProps
	}, {
		ref = $bindable(null),
		class: className,
		portalProps,
		children,
		showCloseButton = true,
		...restProps
	}, {
		ref = $bindable(null),
		class: className,
		...restProps
	}, {
		ref = $bindable(null),
		class: className,
		children,
		showCloseButton = false,
		...restProps
	}, { open = $bindable(false), ...restProps }, {
		ref = $bindable(null),
		class: className,
		...restProps
	} (+16 more)

### Community 4 - "package.json"
Cohesion: 0.15
Nodes (12): @internationalized/date@^3.12.4, shadcn-svelte@^1.8.2, svelte-check@^4.4.0, engines, node, overrides, vite, private (+4 more)

### Community 5 - "devDependencies"
Cohesion: 0.13
Nodes (15): devDependencies, bits-ui@^2.22.0, cn@^0.5.2, concurrently@^10.0.6, @fontsource-variable/inter@^5.3.0, svelte@^5.46.4, tailwind-variants@^3.3.1, tw-animate-css@^1.4.0 (+7 more)

### Community 6 - "alert.svelte"
Cohesion: 0.16
Nodes (9): AlertVariant, alertVariants, {
		ref = $bindable(null),
		class: className,
		variant = "default",
		children,
		...restProps
	}, EmptyMediaVariant, emptyMediaVariants, {
		ref = $bindable(null),
		class: className,
		children,
		variant = "default",
		...restProps
	}, FieldOrientation, fieldVariants (+1 more)

### Community 7 - "go_pkg_go_laravel_com"
Cohesion: 0.18
Nodes (5): Options(), main(), TestTheAPIReportsLaravelsVersion(), TestTheWelcomePageRenders(), New()

### Community 8 - "components.json"
Cohesion: 0.12
Nodes (16): aliases, components, hooks, lib, ui, utils, iconLibrary, menuAccent (+8 more)

### Community 9 - "compilerOptions"
Cohesion: 0.12
Nodes (16): compilerOptions, allowJs, checkJs, esModuleInterop, forceConsistentCasingInFileNames, isolatedModules, module, moduleResolution (+8 more)

### Community 10 - "Customers/Index.svelte"
Cohesion: 0.22
Nodes (6): BadgeVariant, badgeVariants, {
		ref = $bindable(null),
		href,
		class: className,
		variant = "default",
		children,
		...restProps
	}, { customers, filters, pagination, status }, Row, searchForm

### Community 11 - "scripts"
Cohesion: 0.18
Nodes (11): scripts, build, build:ssr, check, check:fix, dev, dev:queue, dev:server (+3 more)

### Community 12 - "showcase-coverage.test.mjs"
Cohesion: 0.11
Nodes (10): ../components/input/input.svelte, components, ignored, imports, missing, script, [uiArg, ...roots], uiDir (+2 more)

### Community 13 - "dependencies"
Cohesion: 0.18
Nodes (11): dependencies, @inertiajs/svelte@^3.8.0, @lucide/svelte@^1.87.0, tailwindcss@^4.3.3, @tailwindcss/vite@^4.3.3, typescript@^5.9.3, vite@npm:@voidzero-dev/vite-plus-core@8.3...., tailwindcss (+3 more)

### Community 14 - "context.Context"
Cohesion: 0.10
Nodes (13): Schedule(), createUsersTable(), createCustomersTable(), addRTAndRWToCustomers(), createSubscriptionsTable(), addSubscriptionIDToCustomers(), createInvoicesTable(), createReceiptsTable() (+5 more)

### Community 15 - "color-pair.svelte"
Cohesion: 0.25
Nodes (6): contrast(), info, level, luminance(), {
		name,
		background,
		foreground,
		class: className,
	}, Rgb

### Community 17 - "field-separator.svelte"
Cohesion: 0.25
Nodes (4): hasContent, {
		ref = $bindable(null),
		class: className,
		children,
		...restProps
	}, {
		ref = $bindable(null),
		class: className,
		...restProps
	}, {
		ref = $bindable(null),
		class: className,
		"data-slot": dataSlot = "separator",
		...restProps
	}

### Community 18 - "interface"
Cohesion: 0.33
Nodes (5): interface, display_name, icon_large, icon_small, short_description

### Community 19 - "vite.config.ts"
Cohesion: 0.18
Nodes (8): @inertiajs/vite@^3.8.0, laravel-vite-plugin@^3.2.0, @sveltejs/vite-plugin-svelte@^7.3.2, vite-plus@1.8.0, @inertiajs/vite, laravel-vite-plugin, @sveltejs/vite-plugin-svelte, vite-plus

### Community 21 - "utils.ts"
Cohesion: 0.15
Nodes (9): {
		ref = $bindable(null),
		class: className,
		children,
		...restProps
	}, {
		ref = $bindable(null),
		class: className,
		children,
		...restProps
	}, {
		ref = $bindable(null),
		class: className,
		children,
		...restProps
	}, {
		ref = $bindable(null),
		class: className,
		children,
		...restProps
	}, {
		ref = $bindable(null),
		class: className,
		children,
		...restProps
	}, {
		ref = $bindable(null),
		class: className,
		children,
		...restProps
	}, {
		ref = $bindable(null),
		class: className,
		children,
		...restProps
	}, {
		ref = $bindable(null),
		class: className,
		children,
		...restProps
	} (+1 more)

### Community 25 - "billing.go"
Cohesion: 0.16
Nodes (9): Filters, InvoiceRow, InvoiceView, PaymentForm, ReceiptRow, InvoiceRow, billableCustomer, Form (+1 more)

### Community 26 - "Subscriptions/Index.svelte"
Cohesion: 0.18
Nodes (7): {
		ref = $bindable(null),
		class: className,
		children,
		...restProps
	}, form, form, { subscriptions, status }, editing, form, { plan }

### Community 27 - "go.laravel.com/config.Env"
Cohesion: 0.36
Nodes (6): configure(), newMonitoring(), RadiusConnectionURL(), radiusDatabaseURL(), routerBaseURL(), New()

### Community 28 - "subscriptions.go"
Cohesion: 0.24
Nodes (6): Unverified(), Invoice, Receipt, Subscription, User, ReceiptView

### Community 30 - "Invoices/Show.svelte"
Cohesion: 0.20
Nodes (6): InputType, Props, {
		ref = $bindable(null),
		value = $bindable(),
		type,
		files = $bindable(),
		class: className,
		"data-slot": dataSlot = "input",
		...restProps
	}, form, { invoice, receipts, payment_status, print_only, status: flashStatus }, Receipt

### Community 31 - "Monitoring"
Cohesion: 0.12
Nodes (6): Monitoring, parseRouterCounter(), radiusAccountingRecord, RadiusConnection, routerClient, routerInterfaceTraffic

### Community 34 - "Customers/Show.svelte"
Cohesion: 0.10
Nodes (11): Connection, Customer, {
        customer,
        invoices,
        connection_history: connectionHistory = [],
        connection_history_unavailable: connectionHistoryUnavailable = false,
    }, Invoice, maxLatency, maxTraffic, monitoring, MonitoringData (+3 more)

### Community 35 - "AppLayout.svelte"
Cohesion: 0.22
Nodes (7): isSidebarOpen, NavLink, page, sections, { title, children }, userInitials, userName

### Community 36 - ".routerInterfaceCounters"
Cohesion: 0.47
Nodes (4): MikroTikMonitoring, pingAssignedAddress(), truncateLogValue(), routerSession

### Community 37 - "button/index.ts"
Cohesion: 0.48
Nodes (5): ButtonProps, ButtonSize, ButtonVariant, buttonVariants, {
		class: className,
		variant = "default",
		size = "default",
		ref = $bindable(null),
		href = undefined,
		type = "button",
		disabled,
		children,
		...restProps
	}

### Community 38 - ".Customer"
Cohesion: 0.47
Nodes (3): CustomerMonitoring, scanRadiusSession(), RadiusMonitoring

### Community 39 - "Form.svelte"
Cohesion: 0.18
Nodes (6): @inertiajs/svelte, pages, Customer, form, { mode, customer, subscriptions, radius_accounts, radius_accounts_available }, RadiusAccount

## Knowledge Gaps
- **2 isolated node(s):** `../components/input/input.svelte`, `app`
  These have ≤1 connection - possible missing edges. (Counts symbols only; 260 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **12 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `svelte` connect `utils.ts` to `Customers/Show.svelte`, `AppLayout.svelte`, `package.json`, `devDependencies`, `alert.svelte`, `Form.svelte`, `button/index.ts`, `bits-ui`, `Customers/Index.svelte`, `field-separator.svelte`, `utils.ts`, `Subscriptions/Index.svelte`, `Invoices/Show.svelte`?**
  _High betweenness centrality (0.073) - this node is a cross-community bridge._
- **What connects `../components/input/input.svelte`, `app` to the rest of the system?**
  _2 weakly-connected nodes found - possible missing edges._
- **Should `customers.go` be split into smaller, more focused modules?**
  _Cohesion score 0.08792270531400966 - nodes in this community are weakly interconnected._
- **Why does `Monitoring` connect `Monitoring` to `customers.go`, `app.go`, `go_pkg_go_laravel_com`, `.routerInterfaceCounters`, `.Customer`, `listeners/example.go`, `go_pkg_go_laravel_com_db`, `radius_check.go`, `context.Context`, `app.go`, `go.laravel.com/config.Env`, `subscriptions.go`, `Inspire`?**
  _High betweenness centrality (0.038) - this node is a cross-community bridge._
- **Should `utils.ts` be split into smaller, more focused modules?**
  _Cohesion score 0.08248587570621468 - nodes in this community are weakly interconnected._
- **Why does `@inertiajs/svelte` connect `Form.svelte` to `Billing/Index.svelte`, `Customers/Show.svelte`, `AppLayout.svelte`, `package.json`, `Customers/Index.svelte`, `dependencies`, `Subscriptions/Index.svelte`, `Invoices/Show.svelte`?**
  _High betweenness centrality (0.029) - this node is a cross-community bridge._
- **Should `bits-ui` be split into smaller, more focused modules?**
  _Cohesion score 0.08953900709219859 - nodes in this community are weakly interconnected._