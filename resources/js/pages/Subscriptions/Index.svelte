<script lang="ts">
    import { useForm } from '@inertiajs/svelte';
    import AppLayout from '../../layouts/AppLayout.svelte';
    import { Button } from '$lib/components/ui/button';
    import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '$lib/components/ui/card';
    import { Input } from '$lib/components/ui/input';
    import { Label } from '$lib/components/ui/label';
    import PlanRow from './PlanRow.svelte';
    let { subscriptions, status }: { subscriptions: { id: number; name: string; price: string; mikrotik_profile: string; customer_count: number }[]; status?: string } = $props();
    const form = useForm({ name: '', price: '', mikrotik_profile: '' });
</script>
<AppLayout title="Subscriptions">
    {#if status}<div class="rounded-md border border-green-200 bg-green-50 px-4 py-3 text-sm text-green-900">{status}</div>{/if}
    <div class="grid items-start gap-6 xl:grid-cols-[minmax(0,1fr)_22rem]">
        <Card class="border-border/70 shadow-sm"><CardHeader><CardTitle>Service plans</CardTitle><CardDescription>Plans assigned to customers and used when generating invoices.</CardDescription></CardHeader><CardContent class="overflow-x-auto"><table class="w-full text-left text-sm"><thead class="border-b text-muted-foreground"><tr><th class="py-3">Plan</th><th>Monthly price</th><th>MikroTik profile</th><th>Customers / actions</th></tr></thead><tbody>{#each subscriptions as plan (plan.id)}<PlanRow {plan} />{:else}<tr><td colspan="4" class="py-10 text-center text-muted-foreground">No plans configured.</td></tr>{/each}</tbody></table></CardContent></Card>
        <Card class="border-border/70 shadow-sm"><CardHeader><CardTitle>Add a plan</CardTitle><CardDescription>Create a subscription option.</CardDescription></CardHeader><CardContent><form class="grid gap-4" onsubmit={(event) => { event.preventDefault(); form.post('/subscriptions', { onSuccess: () => form.reset() }); }}><div class="grid gap-2"><Label for="plan-name">Name</Label><Input id="plan-name" bind:value={form.name} />{#if form.errors.name}<p class="text-sm text-destructive">{form.errors.name}</p>{/if}</div><div class="grid gap-2"><Label for="plan-price">Monthly price (Rp)</Label><Input id="plan-price" type="number" min="0" step="0.01" bind:value={form.price} />{#if form.errors.price}<p class="text-sm text-destructive">{form.errors.price}</p>{/if}</div><div class="grid gap-2"><Label for="plan-profile">MikroTik profile</Label><Input id="plan-profile" bind:value={form.mikrotik_profile} /></div><Button type="submit" disabled={form.processing}>Create plan</Button></form></CardContent></Card>
    </div>
</AppLayout>
