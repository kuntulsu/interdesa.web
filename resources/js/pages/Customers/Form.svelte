<script lang="ts">
    import { useForm } from '@inertiajs/svelte';
    import AppLayout from '../../layouts/AppLayout.svelte';
    import CoordinatePicker from '../../components/CoordinatePicker.svelte';
    import { Button } from '$lib/components/ui/button';
    import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '$lib/components/ui/card';
    import { Input } from '$lib/components/ui/input';
    import { Label } from '$lib/components/ui/label';
    type Customer = { id?: number; nik: string; name: string; address: string; phone: string; rt: string; rw: string; radius_id?: number | null; subscription_id?: number | null; odp_id?: number | null; odp_port?: string | null; latitude?: number | null; longitude?: number | null };
    type RadiusAccount = { id: number; username: string };
    let { mode, customer, subscriptions, radius_accounts, radius_accounts_available, odps }: { mode: 'create' | 'edit'; customer: Customer; subscriptions: { id: number; name: string }[]; radius_accounts: RadiusAccount[]; radius_accounts_available: boolean; odps: { id: number; code: string; name: string }[] } = $props();
    const form = useForm(() => ({ nik: customer.nik ?? '', name: customer.name ?? '', address: customer.address ?? '', phone: customer.phone ?? '', rt: customer.rt ?? '001', rw: customer.rw ?? '001', radius_id: customer.radius_id ?? null as number | null, subscription_id: customer.subscription_id ?? null as number | null, odp_id: customer.odp_id ?? null as number | null, odp_port: customer.odp_port ?? '', latitude: customer.latitude ?? null as number | null, longitude: customer.longitude ?? null as number | null }));
    function submit(event: SubmitEvent) { event.preventDefault(); mode === 'edit' ? form.put(`/customers/${customer.id}`) : form.post('/customers'); }
</script>
<AppLayout title={mode === 'create' ? 'Add customer' : 'Edit customer'}>
    <Card class="max-w-3xl border-border/70 shadow-sm"><CardHeader><CardTitle>{mode === 'create' ? 'Customer details' : customer.name}</CardTitle><CardDescription>Contact and subscription information for this account.</CardDescription></CardHeader><CardContent>
        <form onsubmit={submit} class="grid gap-5 sm:grid-cols-2">
            <div class="grid gap-2"><Label for="nik">NIK</Label><Input id="nik" inputmode="numeric" maxlength={16} bind:value={form.nik} />{#if form.errors.nik}<p class="text-sm text-destructive">{form.errors.nik}</p>{/if}</div>
            <div class="grid gap-2"><Label for="name">Full name</Label><Input id="name" bind:value={form.name} />{#if form.errors.name}<p class="text-sm text-destructive">{form.errors.name}</p>{/if}</div>
            <div class="grid gap-2 sm:col-span-2"><Label for="address">Address</Label><Input id="address" bind:value={form.address} />{#if form.errors.address}<p class="text-sm text-destructive">{form.errors.address}</p>{/if}</div>
            <div class="grid gap-2"><Label for="phone">Phone</Label><Input id="phone" bind:value={form.phone} />{#if form.errors.phone}<p class="text-sm text-destructive">{form.errors.phone}</p>{/if}</div>
            <div class="grid grid-cols-2 gap-3"><div class="grid gap-2"><Label for="rt">RT</Label><Input id="rt" maxlength={3} bind:value={form.rt} /></div><div class="grid gap-2"><Label for="rw">RW</Label><Input id="rw" maxlength={3} bind:value={form.rw} /></div></div>
            <div class="grid gap-2 sm:col-span-2"><Label for="radius-account">RADIUS account</Label><select id="radius-account" class="h-9 rounded-md border border-input bg-background px-3 text-sm" bind:value={form.radius_id}><option value={null}>No linked account</option>{#if customer.radius_id && !radius_accounts.some((account) => account.id === customer.radius_id)}<option value={customer.radius_id}>Current linked account · radcheck #{customer.radius_id}</option>{/if}{#each radius_accounts as account}<option value={account.id}>{account.username} · radcheck #{account.id}</option>{/each}</select>{#if form.errors.radius_id}<p class="text-sm text-destructive">{form.errors.radius_id}</p>{:else if !radius_accounts_available}<p class="text-sm text-muted-foreground">RADIUS accounts could not be loaded. Clear the link or retry when RADIUS is available.</p>{/if}</div>
            <div class="grid gap-2 sm:col-span-2"><Label for="subscription">Subscription plan</Label><select id="subscription" class="h-9 rounded-md border border-input bg-background px-3 text-sm" bind:value={form.subscription_id}><option value={null}>No subscription</option>{#each subscriptions as plan}<option value={plan.id}>{plan.name}</option>{/each}</select></div>
            <div class="grid gap-2"><Label for="odp">Network ODP</Label><select id="odp" class="h-9 rounded-md border border-input bg-background px-3 text-sm" bind:value={form.odp_id}><option value={null}>Not assigned</option>{#each odps as odp}<option value={odp.id}>{odp.code} · {odp.name}</option>{/each}</select></div>
            <div class="grid gap-2"><Label for="odp-port">ODP port</Label><Input id="odp-port" bind:value={form.odp_port} /></div>
            <div class="grid gap-2 sm:col-span-2"><Label>Customer location · click the map to place a pin</Label><CoordinatePicker latitude={form.latitude} longitude={form.longitude} onChange={(latitude, longitude) => { form.latitude = latitude; form.longitude = longitude; }} /><p class="text-xs text-muted-foreground">{form.latitude !== null && form.longitude !== null ? `${form.latitude}, ${form.longitude}` : 'No coordinates selected'}</p></div>
            <div class="flex justify-end gap-2 sm:col-span-2"><Button href={customer.id ? `/customers/${customer.id}` : '/customers'} variant="outline">Cancel</Button><Button type="submit" disabled={form.processing}>{mode === 'create' ? 'Create customer' : 'Save changes'}</Button></div>
        </form>
    </CardContent></Card>
</AppLayout>
