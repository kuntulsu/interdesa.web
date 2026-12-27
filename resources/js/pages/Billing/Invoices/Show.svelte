<script lang="ts">
    import { useForm } from '@inertiajs/svelte';
    import AppLayout from '../../../layouts/AppLayout.svelte';
    import { Button } from '$lib/components/ui/button';
    import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '$lib/components/ui/card';
    import { Input } from '$lib/components/ui/input';
    import { Label } from '$lib/components/ui/label';
    import { Badge } from '$lib/components/ui/badge';
    type Receipt = { id: number; receipt_number: string; amount: string; received_at: string; payment_method: string; operator?: string; reference?: string };
    let { invoice, receipts, payment_status, print_only, status: flashStatus }: { invoice: { id: number; invoice_number: string; customer_id: number; customer_name: string; customer_address: string; subscription_name: string; billing_period: string; amount: string; paid: string; balance: string; issued_at: string; due_at: string }; receipts: Receipt[]; payment_status: string; print_only: boolean; status?: string } = $props();
    const form = useForm({ amount: '', payment_method: 'Cash', reference: '', notes: '' });
    const money = (value: string) => new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(Number(value));
    $effect(() => { if (print_only) window.addEventListener('load', () => window.print(), { once: true }); });
</script>
<svelte:head><title>Invoice {invoice.invoice_number} · Interdesa</title></svelte:head>
{#if print_only}
    <main class="mx-auto max-w-3xl p-8 text-foreground print:max-w-none print:p-0">
        <div class="mb-6 flex justify-between print:hidden"><h1 class="text-xl font-semibold">Invoice {invoice.invoice_number}</h1><Button onclick={() => window.print()}>Print invoice</Button></div>
        <article class="grid gap-8 border border-border p-8 print:border-0 print:p-0">
            <header class="flex items-start justify-between border-b pb-6"><div class="flex items-center gap-4"><img src="/images/interdesa-icon.png" alt="Interdesa" class="size-14 rounded-xl" /><div><p class="text-sm font-semibold uppercase tracking-widest text-muted-foreground">Invoice</p><h1 class="mt-1 font-mono text-2xl font-semibold">{invoice.invoice_number}</h1><p class="text-sm text-muted-foreground">{invoice.billing_period}</p></div></div><div class="text-right text-sm"><p>Issued {invoice.issued_at}</p><p>Due {invoice.due_at}</p></div></header>
            <section><h2 class="text-xs font-semibold uppercase tracking-wide text-muted-foreground">Bill to</h2><p class="mt-2 font-medium">{invoice.customer_name}</p><p class="text-sm text-muted-foreground">{invoice.customer_address}</p></section>
            <section class="flex justify-between border-y py-6"><div><p class="font-medium">{invoice.subscription_name}</p><p class="text-sm text-muted-foreground">{invoice.billing_period}</p></div><p class="text-xl font-semibold">{money(invoice.amount)}</p></section>
            <dl class="ml-auto grid w-full max-w-sm gap-2 text-sm"><div class="flex justify-between"><dt>Total</dt><dd>{money(invoice.amount)}</dd></div><div class="flex justify-between"><dt>Paid</dt><dd>{money(invoice.paid)}</dd></div><div class="flex justify-between border-t pt-2 font-semibold"><dt>Balance due</dt><dd>{money(invoice.balance)}</dd></div></dl>
        </article>
    </main>
{:else}
    <AppLayout title={`Invoice ${invoice.invoice_number}`}>
        <div class="flex flex-wrap justify-between gap-3"><Button href="/billing" variant="outline">Back to billing</Button><Button href={`/billing/invoices/${invoice.id}?print=1`} target="_blank" rel="noopener" variant="outline">Print invoice</Button></div>
        {#if flashStatus}<div class="rounded-md border border-green-200 bg-green-50 px-4 py-3 text-sm text-green-900">{flashStatus}</div>{/if}
        <Card class="border-border/70 shadow-sm"><CardHeader class="flex-row items-start justify-between"><div><CardTitle class="font-mono">{invoice.invoice_number}</CardTitle><CardDescription>{invoice.billing_period} · Issued {invoice.issued_at}</CardDescription></div><Badge variant={payment_status === 'paid' ? 'secondary' : payment_status === 'overdue' ? 'destructive' : 'outline'}>{payment_status}</Badge></CardHeader><CardContent class="grid gap-8 sm:grid-cols-2"><section><p class="text-xs font-semibold uppercase text-muted-foreground">Bill to</p><p class="mt-2 font-medium">{invoice.customer_name}</p><p class="text-sm text-muted-foreground">{invoice.customer_address}</p></section><section class="sm:text-right"><p class="text-sm text-muted-foreground">{invoice.subscription_name}</p><p class="my-2 text-3xl font-semibold">{money(invoice.amount)}</p><p class="text-sm text-muted-foreground">Due {invoice.due_at}</p><p class="mt-2 text-sm">Paid: {money(invoice.paid)}</p><p class="text-sm font-semibold">Balance: {money(invoice.balance)}</p></section></CardContent></Card>
        <div class="grid items-start gap-6 xl:grid-cols-[minmax(0,1fr)_22rem]">
            <Card class="border-border/70 shadow-sm"><CardHeader><CardTitle>Payment receipts</CardTitle><CardDescription>Internal receipts for this invoice.</CardDescription></CardHeader><CardContent class="overflow-x-auto"><table class="w-full text-left text-sm"><thead class="border-b text-muted-foreground"><tr><th class="py-3">Receipt</th><th>Amount</th><th>Received</th><th>Operator</th></tr></thead><tbody>{#each receipts as receipt}<tr class="border-b last:border-0"><td class="py-3"><a class="font-mono text-xs hover:underline" href={`/billing/receipts/${receipt.id}`}>{receipt.receipt_number}</a></td><td>{money(receipt.amount)}</td><td>{receipt.received_at}</td><td>{receipt.operator ?? '—'}</td></tr>{:else}<tr><td colspan="4" class="py-10 text-center text-muted-foreground">No payments recorded yet.</td></tr>{/each}</tbody></table></CardContent></Card>
            {#if Number(invoice.balance) > 0}<Card class="border-border/70 shadow-sm"><CardHeader><CardTitle>Record a payment</CardTitle><CardDescription>Remaining balance: {money(invoice.balance)}</CardDescription></CardHeader><CardContent><form class="grid gap-4" onsubmit={(event) => { event.preventDefault(); form.post(`/billing/invoices/${invoice.id}/receipts`); }}><div class="grid gap-2"><Label for="amount">Amount (Rp)</Label><Input id="amount" type="number" min="0.01" max={invoice.balance} step="0.01" bind:value={form.amount} />{#if form.errors.amount}<p class="text-sm text-destructive">{form.errors.amount}</p>{/if}</div><div class="grid gap-2"><Label for="method">Payment method</Label><select id="method" class="h-9 rounded-md border border-input bg-background px-3 text-sm" bind:value={form.payment_method}><option>Cash</option><option>Bank transfer</option><option>Other</option></select></div><div class="grid gap-2"><Label for="reference">Reference (optional)</Label><Input id="reference" bind:value={form.reference} /></div><div class="grid gap-2"><Label for="notes">Notes (optional)</Label><Input id="notes" bind:value={form.notes} /></div><Button type="submit" disabled={form.processing}>Record payment</Button></form></CardContent></Card>{/if}
        </div>
    </AppLayout>
{/if}
