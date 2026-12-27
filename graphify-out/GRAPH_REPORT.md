# Graph Report - go  (2026-12-27)

## Corpus Check
- 167 files · ~40,714 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 11 file(s) not represented in the graph (top: (none) 5, .toml 1, .example 1)

## Summary
- 729 nodes · 1652 edges · 45 communities (36 shown, 9 thin omitted)
- Extraction: 100% EXTRACTED · 0% INFERRED · 0% AMBIGUOUS · INFERRED: 4 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Community Hubs (Navigation)
- go.laravel.com/web.Request
- Billing/Index.svelte
- utils.ts
- bits-ui
- Network/Index.svelte
- devDependencies
- alert.svelte
- go_pkg_go_laravel_com
- components.json
- compilerOptions
- Customers/Index.svelte
- scripts
- showcase-coverage.test.mjs
- dependencies
- billing.go
- color-pair.svelte
- network/network.go
- field-separator.svelte
- interface
- Services
- resources_js_lib_utils_cn
- docs-path.sh
- app
- context.Context
- Subscriptions/Index.svelte
- go_pkg_context
- User
- customers.go
- @inertiajs/svelte
- Monitoring
- app.go
- alert.svelte
- Customers/Show.svelte
- AppLayout.svelte
- Inspire
- button/index.ts
- showcase-coverage.mjs
- Invoices/Show.svelte
- leaflet.d.ts
- input.svelte
- schedule.go
- vite.config.ts
- listeners/example.go

## God Nodes (most connected - your core abstractions)
1. `Monitoring` - 54 edges
2. `svelte` - 52 edges
3. `WithElementRef` - 41 edges
4. `bits-ui` - 24 edges
5. `User` - 22 edges
6. `Customer` - 17 edges
7. `Invoice` - 17 edges
8. `Receipt` - 17 edges
9. `Subscription` - 17 edges
10. `@inertiajs/svelte` - 15 edges

## Surprising Connections (you probably didn't know these)
- `setEndpoint()` --references--> `NetworkLink`  [EXTRACTED]
  handlers/network/network.go → models/network.go
- `radiusAccountOptions()` --references--> `RadiusCheck`  [EXTRACTED]
  handlers/customers/customers.go → models/radius_check.go
- `Generate()` --calls--> `GenerateMonthlyInvoices()`  [EXTRACTED]
  handlers/billing/billing.go → services/monthly_invoice_generator.go
- `Show()` --calls--> `From()`  [EXTRACTED]
  handlers/customermonitoring/customermonitoring.go → services/services.go
- `Show()` --calls--> `From()`  [EXTRACTED]
  handlers/customers/customers.go → services/services.go

## Import Cycles
- None detected.

## Communities (45 total, 9 thin omitted)

### Community 0 - "go.laravel.com/web.Request"
Cohesion: 0.12
Nodes (29): share(), Generate(), RecordPayment(), Show(), Destroy(), Index(), Show(), Store() (+21 more)

### Community 1 - "Billing/Index.svelte"
Cohesion: 0.16
Nodes (9): generateForm, { invoices, filters, stats, status }, searchForm, { receipt }, cards, Metrics, { metrics }, shortcuts (+1 more)

### Community 2 - "utils.ts"
Cohesion: 0.07
Nodes (30): svelte, {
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
		size = "default",
		...restProps
	} (+22 more)

### Community 3 - "bits-ui"
Cohesion: 0.10
Nodes (25): bits-ui, @lucide/svelte, {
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
	} (+17 more)

### Community 4 - "Network/Index.svelte"
Cohesion: 0.05
Nodes (36): leaflet@^1.9.4, leaflet, { latitude, longitude, onChange }, ready, Link, markerSymbols, Node, { nodes, links, drawing = false, startNode, endNode, onGeometryChange } (+28 more)

### Community 5 - "devDependencies"
Cohesion: 0.10
Nodes (27): devDependencies, bits-ui@^2.22.0, cn@^0.5.2, concurrently@^10.0.6, @fontsource-variable/inter@^5.3.0, @internationalized/date@^3.12.4, shadcn-svelte@^1.8.2, svelte@^5.46.4 (+19 more)

### Community 6 - "alert.svelte"
Cohesion: 0.22
Nodes (6): EmptyMediaVariant, emptyMediaVariants, {
		ref = $bindable(null),
		class: className,
		children,
		variant = "default",
		...restProps
	}, FieldOrientation, fieldVariants, {
		ref = $bindable(null),
		class: className,
		orientation = "vertical",
		children,
		...restProps
	}

### Community 7 - "go_pkg_go_laravel_com"
Cohesion: 0.18
Nodes (5): Options(), main(), TestTheAPIReportsLaravelsVersion(), TestGuestsAreRedirectedToLoginFromHome(), New()

### Community 8 - "components.json"
Cohesion: 0.12
Nodes (16): aliases, components, hooks, lib, ui, utils, iconLibrary, menuAccent (+8 more)

### Community 9 - "compilerOptions"
Cohesion: 0.12
Nodes (16): compilerOptions, allowJs, checkJs, esModuleInterop, forceConsistentCasingInFileNames, isolatedModules, module, moduleResolution (+8 more)

### Community 10 - "Customers/Index.svelte"
Cohesion: 0.33
Nodes (3): { customers, filters, pagination, status }, Row, searchForm

### Community 11 - "scripts"
Cohesion: 0.18
Nodes (11): scripts, build, build:ssr, check, check:fix, dev, dev:queue, dev:server (+3 more)

### Community 13 - "dependencies"
Cohesion: 0.15
Nodes (13): dependencies, @inertiajs/svelte@^3.8.0, @inertiajs/vite@^3.8.0, @lucide/svelte@^1.87.0, tailwindcss@^4.3.3, @tailwindcss/vite@^4.3.3, typescript@^5.9.3, vite@npm:@voidzero-dev/vite-plus-core@8.3.... (+5 more)

### Community 14 - "billing.go"
Cohesion: 0.16
Nodes (12): Filters, InvoiceRow, InvoiceView, PaymentForm, ReceiptRow, InvoiceRow, Index(), invoiceFor() (+4 more)

### Community 15 - "color-pair.svelte"
Cohesion: 0.25
Nodes (6): contrast(), info, level, luminance(), {
		name,
		background,
		foreground,
		class: className,
	}, Rgb

### Community 16 - "network/network.go"
Cohesion: 0.22
Nodes (13): endpointCoordinates(), setEndpoint(), StoreLink(), StoreNode(), validateCoordinates(), validateEndpoint(), validateNodeParent(), Endpoint (+5 more)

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

### Community 19 - "Services"
Cohesion: 0.23
Nodes (8): configure(), API(), Web(), newMonitoring(), RadiusConnectionURL(), radiusDatabaseURL(), routerBaseURL(), New()

### Community 21 - "resources_js_lib_utils_cn"
Cohesion: 0.16
Nodes (7): {
		rows,
		states = ["default", "hover", "focus", "active", "disabled"],
		render,
		class: className,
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
	}

### Community 25 - "context.Context"
Cohesion: 0.16
Nodes (4): createCacheTable(), createJobsTable(), database(), GenerateMonthlyInvoices()

### Community 26 - "Subscriptions/Index.svelte"
Cohesion: 0.15
Nodes (10): Customer, form, { mode, customer, subscriptions, radius_accounts, radius_accounts_available, odps }, RadiusAccount, form, form, { subscriptions, status }, editing (+2 more)

### Community 27 - "go_pkg_context"
Cohesion: 0.09
Nodes (15): createUsersTable(), createCustomersTable(), addRTAndRWToCustomers(), createSubscriptionsTable(), addSubscriptionIDToCustomers(), createInvoicesTable(), createReceiptsTable(), addSuspendedAtToCustomers() (+7 more)

### Community 28 - "User"
Cohesion: 0.10
Nodes (12): Unverified(), Customer, Invoice, NetworkLink, ODC, ODP, RadiusCheck, Receipt (+4 more)

### Community 29 - "customers.go"
Cohesion: 0.15
Nodes (14): CustomerRow, Filters, Form, ODPOption, SubscriptionOption, UpdateForm, Create(), Edit() (+6 more)

### Community 31 - "Monitoring"
Cohesion: 0.12
Nodes (13): CustomerMonitoring, MikroTikMonitoring, Monitoring, parseRouterCounter(), pingAssignedAddress(), scanRadiusSession(), truncateLogValue(), radiusAccountingRecord (+5 more)

### Community 32 - "app.go"
Cohesion: 0.13
Nodes (3): Metrics, Channels(), Services

### Community 33 - "alert.svelte"
Cohesion: 0.28
Nodes (5): AlertVariant, alertVariants, {
		ref = $bindable(null),
		class: className,
		children,
		...restProps
	}, {
		ref = $bindable(null),
		class: className,
		variant = "default",
		children,
		...restProps
	}, {
		ref = $bindable(null),
		class: className,
		children,
		...restProps
	}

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

### Community 38 - "showcase-coverage.mjs"
Cohesion: 0.22
Nodes (8): components, ignored, imports, missing, [uiArg, ...roots], uiDir, visited, walk()

### Community 39 - "Invoices/Show.svelte"
Cohesion: 0.24
Nodes (6): BadgeVariant, badgeVariants, {
		ref = $bindable(null),
		href,
		class: className,
		variant = "default",
		children,
		...restProps
	}, form, { invoice, receipts, payment_status, print_only, status: flashStatus }, Receipt

### Community 40 - "leaflet.d.ts"
Cohesion: 0.40
Nodes (4): leaflet, LatLngExpression, Map, Polyline

### Community 41 - "input.svelte"
Cohesion: 0.50
Nodes (3): InputType, Props, {
		ref = $bindable(null),
		value = $bindable(),
		type,
		files = $bindable(),
		class: className,
		"data-slot": dataSlot = "input",
		...restProps
	}

### Community 43 - "vite.config.ts"
Cohesion: 0.20
Nodes (6): laravel-vite-plugin@^3.2.0, @sveltejs/vite-plugin-svelte@^7.3.2, vite-plus@1.8.0, laravel-vite-plugin, @sveltejs/vite-plugin-svelte, vite-plus

## Knowledge Gaps
- **2 isolated node(s):** `app`, `../components/input/input.svelte`
  These have ≤1 connection - possible missing edges. (Counts symbols only; 314 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **9 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `svelte` connect `utils.ts` to `alert.svelte`, `Customers/Show.svelte`, `AppLayout.svelte`, `Network/Index.svelte`, `devDependencies`, `button/index.ts`, `Invoices/Show.svelte`, `bits-ui`, `alert.svelte`, `input.svelte`, `field-separator.svelte`, `resources_js_lib_utils_cn`, `@inertiajs/svelte`?**
  _High betweenness centrality (0.064) - this node is a cross-community bridge._
- **What connects `app`, `../components/input/input.svelte` to the rest of the system?**
  _2 weakly-connected nodes found - possible missing edges._
- **Should `go.laravel.com/web.Request` be split into smaller, more focused modules?**
  _Cohesion score 0.11693548387096774 - nodes in this community are weakly interconnected._
- **Why does `Monitoring` connect `Monitoring` to `app.go`, `listeners/example.go`, `billing.go`, `network/network.go`, `Services`, `context.Context`, `go_pkg_context`, `User`, `customers.go`?**
  _High betweenness centrality (0.032) - this node is a cross-community bridge._
- **Should `utils.ts` be split into smaller, more focused modules?**
  _Cohesion score 0.07305669199298656 - nodes in this community are weakly interconnected._
- **Why does `@inertiajs/svelte` connect `@inertiajs/svelte` to `Billing/Index.svelte`, `Customers/Show.svelte`, `AppLayout.svelte`, `Network/Index.svelte`, `devDependencies`, `Invoices/Show.svelte`, `Customers/Index.svelte`, `dependencies`, `Subscriptions/Index.svelte`?**
  _High betweenness centrality (0.028) - this node is a cross-community bridge._
- **Should `bits-ui` be split into smaller, more focused modules?**
  _Cohesion score 0.09551020408163265 - nodes in this community are weakly interconnected._