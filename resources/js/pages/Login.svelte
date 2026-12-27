<script lang="ts">
    import { useForm } from '@inertiajs/svelte';
    import { Button } from '$lib/components/ui/button';
    import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '$lib/components/ui/card';
    import { Input } from '$lib/components/ui/input';
    import { Label } from '$lib/components/ui/label';

    const form = useForm({ email: '', password: '' });
</script>

<svelte:head><title>Sign in · Interdesa</title></svelte:head>
<main class="grid min-h-screen place-items-center bg-muted/30 p-4">
    <Card class="w-full max-w-md border-border/70 shadow-lg shadow-black/5">
        <CardHeader class="items-center text-center">
            <img src="/images/interdesa-icon.png" alt="Interdesa" class="mb-2 size-14 rounded-2xl" />
            <CardTitle>Welcome back</CardTitle><CardDescription>Sign in to manage customers and billing.</CardDescription>
        </CardHeader>
        <CardContent>
            <form onsubmit={(event) => { event.preventDefault(); form.post('/login'); }} class="grid gap-5">
                <div class="grid gap-2"><Label for="email">Email</Label><Input id="email" type="email" bind:value={form.email} autocomplete="username" />{#if form.errors.email}<p class="text-sm text-destructive">{form.errors.email}</p>{/if}</div>
                <div class="grid gap-2"><Label for="password">Password</Label><Input id="password" type="password" bind:value={form.password} autocomplete="current-password" />{#if form.errors.password}<p class="text-sm text-destructive">{form.errors.password}</p>{/if}</div>
                <Button type="submit" disabled={form.processing}>{form.processing ? 'Signing in…' : 'Sign in'}</Button>
                {#if form.errors.email && !form.errors.password}<p class="text-sm text-destructive">{form.errors.email}</p>{/if}
            </form>
        </CardContent>
    </Card>
</main>
