<script lang="ts">
    import { Link, router, useForm } from '@inertiajs/svelte';
    import AppLayout from '../../layouts/AppLayout.svelte';
    import { Button } from '$lib/components/ui/button';
    import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '$lib/components/ui/card';
    import { Input } from '$lib/components/ui/input';
    import { Badge } from '$lib/components/ui/badge';

    type Row = { id: number; name: string; address: string; phone: string; rt: string; rw: string; subscription_name?: string; manual_suspended_at?: string; suspended_at?: string };
    let { customers, filters, pagination, status }: { customers: Row[]; filters: { search: string }; pagination: { current_page: number; last_page: number; total: number }; status?: string } = $props();
    const searchForm = useForm(() => ({ search: filters.search }));
    function search(event: SubmitEvent) { event.preventDefault(); router.get('/customers', { search: searchForm.search }, { preserveState: true, replace: true }); }
</script>
<AppLayout title="Customers">
    <Card class="border-border/70 shadow-sm">
        <CardHeader class="gap-4 sm:flex-row sm:items-center sm:justify-between"><div><CardTitle>Customer directory</CardTitle><CardDescription>{pagination.total.toLocaleString()} customer records</CardDescription></div><div class="flex gap-2"><form onsubmit={search}><Input type="search" placeholder="Search name, phone, or NIK" aria-label="Search customers" bind:value={searchForm.search} /></form><Button href="/customers/create">Add customer</Button></div></CardHeader>
        {#if status}<div class="mx-6 mb-4 rounded-md border border-green-200 bg-green-50 px-4 py-3 text-sm text-green-900">{status}</div>{/if}
        <CardContent class="overflow-x-auto">
            <table class="w-full text-left text-sm"><thead class="border-b text-muted-foreground"><tr><th class="px-3 py-3 font-medium">Customer</th><th class="px-3 py-3 font-medium">Address</th><th class="px-3 py-3 font-medium">Plan</th><th class="px-3 py-3 font-medium">Status</th><th class="px-3 py-3"></th></tr></thead><tbody>
                {#each customers as customer}<tr class="border-b last:border-0"><td class="px-3 py-4"><Link href={`/customers/${customer.id}`} class="font-medium hover:underline">{customer.name}</Link><p class="mt-1 text-muted-foreground">{customer.phone}</p></td><td class="max-w-xs px-3 py-4 text-muted-foreground">{customer.address} · RT {customer.rt}/RW {customer.rw}</td><td class="px-3 py-4">{customer.subscription_name ?? 'No plan'}</td><td class="px-3 py-4">{#if customer.manual_suspended_at || customer.suspended_at}<Badge variant="destructive">Suspended</Badge>{:else}<Badge variant="secondary">Active</Badge>{/if}</td><td class="px-3 py-4 text-right"><Button href={`/customers/${customer.id}/edit`} variant="outline" size="sm">Edit</Button></td></tr>{:else}<tr><td colspan="5" class="px-3 py-12 text-center text-muted-foreground">No customers found.</td></tr>{/each}
            </tbody></table>
            {#if pagination.last_page > 1}<div class="flex items-center justify-between border-t pt-4 text-sm"><span class="text-muted-foreground">Page {pagination.current_page} of {pagination.last_page}</span><div class="flex gap-2"><Button variant="outline" size="sm" disabled={pagination.current_page <= 1} onclick={() => router.get('/customers', { search: filters.search, page: pagination.current_page - 1 })}>Previous</Button><Button variant="outline" size="sm" disabled={pagination.current_page >= pagination.last_page} onclick={() => router.get('/customers', { search: filters.search, page: pagination.current_page + 1 })}>Next</Button></div></div>{/if}
        </CardContent>
    </Card>
</AppLayout>
