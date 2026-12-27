package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_11_28_062726_create_customers_table", Run: createCustomersTable},
	{Name: "2026_11_30_080544_add_rt_rw_to_customers_table", Run: addRTAndRWToCustomers},
	{Name: "2026_11_30_095431_create_subscriptions_table", Run: createSubscriptionsTable},
	{Name: "2026_11_30_095433_add_subscription_id_to_customers_table", Run: addSubscriptionIDToCustomers},
	{Name: "2026_11_30_105609_create_invoices_table", Run: createInvoicesTable},
	{Name: "2026_11_30_105611_create_receipts_table", Run: createReceiptsTable},
	{Name: "2026_11_30_115853_add_suspended_at_to_customers_table", Run: addSuspendedAtToCustomers},
	{Name: "2026_11_30_121619_add_manual_suspended_at_to_customers_table", Run: addManualSuspendedAtToCustomers},
	{Name: "2026_12_03_080016_add_recorded_by_to_receipts_table", Run: addRecordedByToReceipts},
	{Name: "2026_12_10_090000_create_sfps_table", Run: createSfpsTable},
	{Name: "2026_12_10_090001_create_odcs_table", Run: createOdcsTable},
	{Name: "2026_12_10_090002_create_odps_table", Run: createOdpsTable},
	{Name: "2026_12_10_090003_add_network_location_to_customers_table", Run: addNetworkLocationToCustomers},
	{Name: "2026_12_10_090004_create_network_links_table", Run: createNetworkLinksTable},
}
