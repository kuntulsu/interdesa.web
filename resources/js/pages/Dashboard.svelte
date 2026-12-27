<script lang="ts">
    import { Link } from '@inertiajs/svelte';
    import AppLayout from '../layouts/AppLayout.svelte';
    import { Button } from '$lib/components/ui/button';
    import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '$lib/components/ui/card';
    import ArrowUpRightIcon from '@lucide/svelte/icons/arrow-up-right';
    import CreditCardIcon from '@lucide/svelte/icons/credit-card';
    import FileTextIcon from '@lucide/svelte/icons/file-text';
    import ReceiptIcon from '@lucide/svelte/icons/receipt';
    import UsersIcon from '@lucide/svelte/icons/users';

    type Metrics = { customers: number; subscriptions: number; open_invoices: number; paid_this_month: number };
    let { metrics }: { metrics: Metrics } = $props();
    const cards = $derived([
        { label: 'Customers', value: metrics.customers, hint: 'Registered accounts', href: '/customers', icon: UsersIcon },
        { label: 'Subscriptions', value: metrics.subscriptions, hint: 'Available plans', href: '/subscriptions', icon: CreditCardIcon },
        { label: 'Open invoices', value: metrics.open_invoices, hint: 'Awaiting full payment', href: '/billing', icon: FileTextIcon },
        { label: 'Receipts this month', value: metrics.paid_this_month, hint: 'Payments recorded', href: '/billing', icon: ReceiptIcon },
    ]);
    const shortcuts = [
        { title: 'Add a customer', description: 'Create a customer account and assign a plan.', href: '/customers/create', icon: UsersIcon },
        { title: 'Manage plans', description: 'Review subscription prices and MikroTik profiles.', href: '/subscriptions', icon: CreditCardIcon },
        { title: 'Review billing', description: 'Generate invoices and record customer payments.', href: '/billing', icon: ReceiptIcon },
    ];
</script>

<AppLayout title="Dashboard">
    <section class="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
        <div>
            <h2 class="text-lg font-semibold tracking-tight">Workspace overview</h2>
            <p class="mt-1 text-sm text-muted-foreground">A quick look at customer accounts and billing activity.</p>
        </div>
        <div class="flex flex-wrap gap-2">
            <Button href="/billing" variant="outline">Open billing</Button>
            <Button href="/customers/create">Add customer</Button>
        </div>
    </section>

    <section aria-label="Key metrics" class="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        {#each cards as card}
            {@const Icon = card.icon}
            <Link href={card.href} class="group rounded-xl focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2">
                <Card class="h-full border-border/70 shadow-none transition-colors group-hover:border-border group-hover:bg-card/80">
                    <CardHeader class="flex-row items-start justify-between gap-4 pb-3">
                        <div class="grid gap-1.5">
                            <CardDescription>{card.label}</CardDescription>
                            <CardTitle class="text-3xl tabular-nums">{card.value.toLocaleString()}</CardTitle>
                        </div>
                        <span class="flex size-9 shrink-0 items-center justify-center rounded-lg bg-primary/10 text-primary">
                            <Icon class="size-4" />
                        </span>
                    </CardHeader>
                    <CardContent class="flex items-center justify-between text-sm text-muted-foreground">
                        <span>{card.hint}</span>
                        <ArrowUpRightIcon class="size-4 opacity-0 transition-opacity group-hover:opacity-100" />
                    </CardContent>
                </Card>
            </Link>
        {/each}
    </section>

    <Card class="border-border/70 shadow-none">
        <CardHeader>
            <CardTitle>Quick access</CardTitle>
            <CardDescription>Common tasks for managing your service.</CardDescription>
        </CardHeader>
        <CardContent class="grid gap-3 md:grid-cols-3">
            {#each shortcuts as shortcut}
                {@const Icon = shortcut.icon}
                <Link
                    href={shortcut.href}
                    class="group flex min-w-0 items-start gap-3 rounded-lg border border-border/70 p-4 transition-colors hover:bg-muted/50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                >
                    <span class="flex size-9 shrink-0 items-center justify-center rounded-md bg-primary/10 text-primary">
                        <Icon class="size-4" />
                    </span>
                    <span class="min-w-0 flex-1">
                        <span class="flex items-center justify-between gap-2 text-sm font-medium">
                            {shortcut.title}
                            <ArrowUpRightIcon class="size-4 shrink-0 text-muted-foreground transition-transform group-hover:-translate-y-0.5 group-hover:translate-x-0.5" />
                        </span>
                        <span class="mt-1 block text-sm leading-5 text-muted-foreground">{shortcut.description}</span>
                    </span>
                </Link>
            {/each}
        </CardContent>
    </Card>
</AppLayout>
