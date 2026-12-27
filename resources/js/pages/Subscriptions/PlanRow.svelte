<script lang="ts">
    import { router, useForm } from '@inertiajs/svelte';
    import { Button } from '$lib/components/ui/button';
    import { Input } from '$lib/components/ui/input';
    import { Label } from '$lib/components/ui/label';

    let { plan }: { plan: { id: number; name: string; price: string; mikrotik_profile: string; customer_count: number } } = $props();
    const form = useForm(() => ({ name: plan.name, price: plan.price, mikrotik_profile: plan.mikrotik_profile ?? '' }));
    const money = (value: string) => new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(Number(value));
    let editing = $state(false);
    function save(event: SubmitEvent) { event.preventDefault(); form.put(`/subscriptions/${plan.id}`, { onSuccess: () => { editing = false; } }); }
</script>

{#if editing}
    <tr class="border-b last:border-0"><td colspan="4" class="py-4"><form class="grid gap-3 sm:grid-cols-[1fr_10rem_1fr_auto_auto] sm:items-end" onsubmit={save}><div class="grid gap-1"><Label for={`plan-name-${plan.id}`}>Name</Label><Input id={`plan-name-${plan.id}`} bind:value={form.name} /></div><div class="grid gap-1"><Label for={`plan-price-${plan.id}`}>Monthly price</Label><Input id={`plan-price-${plan.id}`} type="number" min="0" step="0.01" bind:value={form.price} /></div><div class="grid gap-1"><Label for={`plan-profile-${plan.id}`}>MikroTik profile</Label><Input id={`plan-profile-${plan.id}`} bind:value={form.mikrotik_profile} /></div><Button type="submit" size="sm" disabled={form.processing}>Save</Button><Button type="button" size="sm" variant="outline" onclick={() => { editing = false; form.reset(); }}>Cancel</Button></form></td></tr>
{:else}
    <tr class="border-b last:border-0"><td class="py-4 font-medium">{plan.name}</td><td>{money(plan.price)}</td><td>{plan.mikrotik_profile || '—'}</td><td><div class="flex items-center justify-between gap-3"><span>{plan.customer_count}</span><div class="flex gap-2"><Button size="sm" variant="outline" onclick={() => (editing = true)}>Edit</Button><Button size="sm" variant="destructive" onclick={() => { if (window.confirm(`Delete the ${plan.name} plan?`)) router.delete(`/subscriptions/${plan.id}`); }}>Delete</Button></div></div></td></tr>
{/if}
