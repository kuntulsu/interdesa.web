<script lang="ts">
    import { router } from '@inertiajs/svelte';
    import { Button } from '$lib/components/ui/button';
    import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '$lib/components/ui/card';
    let { status, message }: { status: number; message: string } = $props();
</script>
<svelte:head><title>{status} · Interdesa</title></svelte:head>
<main class="grid min-h-screen place-items-center bg-muted/30 p-4"><Card class="w-full max-w-lg border-border/70 shadow-sm"><CardHeader><p class="text-sm font-semibold text-primary">Error {status}</p><CardTitle>We couldn’t open this page</CardTitle><CardDescription>{message || 'Please return to the app and try again.'}</CardDescription></CardHeader><CardContent><Button onclick={() => router.visit('/dashboard')}>Back to dashboard</Button></CardContent></Card></main>
