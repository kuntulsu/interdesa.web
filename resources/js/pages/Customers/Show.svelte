<script lang="ts">
    import { onMount } from 'svelte';
    import { Link, router } from '@inertiajs/svelte';
    import AppLayout from '../../layouts/AppLayout.svelte';
    import { Button } from '$lib/components/ui/button';
    import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '$lib/components/ui/card';
    import { Badge } from '$lib/components/ui/badge';

    type MonitoringData = {
        radius: { state: string; username?: string; address?: string; caller_id?: string; started_at?: string; last_accounting_at?: string; upload_bytes: number; download_bytes: number };
        mikrotik: { state: string; username?: string; address?: string; latency_ms?: number | null; caller_id?: string; session_id?: string; uptime?: string; upload_bytes: number; download_bytes: number };
    };
    type Customer = {
        id: number;
        name: string;
        address: string;
        phone: string;
        rt: string;
        rw: string;
        radius_id?: number | null;
        radius_check?: { id: number; username: string };
        subscription?: { name: string; price: string };
        manual_suspended_at?: string;
        suspended_at?: string;
    };
    type Connection = {
        session_id: string;
        started_at?: string;
        stopped_at?: string | null;
        duration: number;
        address?: string | null;
        caller_id?: string | null;
        upload_bytes: number;
        download_bytes: number;
        terminate_cause?: string | null;
    };
    type Invoice = { id: number; invoice_number: string; billing_period: string; subscription_name: string; amount: string; paid: string; balance: string; due_at: string };

    let {
        customer,
        invoices,
        connection_history: connectionHistory = [],
        connection_history_unavailable: connectionHistoryUnavailable = false,
    }: { customer: Customer; invoices: Invoice[]; connection_history?: Connection[]; connection_history_unavailable?: boolean } = $props();

    let monitoring = $state<MonitoringData | null>(null);
    let traffic = $state({ upload: 0, download: 0 });
    let trafficHistory = $state<{ upload: number; download: number; latency: number | null }[]>([]);
    let monitoringUnavailable = $state(false);

    const chartWidth = 600;
    const chartHeight = 140;
    const chartPadding = 8;
    const maxTraffic = $derived(Math.max(1, ...trafficHistory.flatMap((sample) => [sample.upload, sample.download])));
    const maxLatency = $derived(Math.max(10, ...trafficHistory.map((sample) => sample.latency ?? 0)));
    const chartPath = (key: 'upload' | 'download' | 'latency') => {
        const values = trafficHistory.map((sample) => sample[key]);
        const valid = values.map((value, index) => ({ value, index })).filter((point): point is { value: number; index: number } => point.value !== null);
        if (valid.length < 2) return '';
        return valid.map(({ value, index }, pointIndex) => {
            const x = chartPadding + (index / Math.max(1, trafficHistory.length - 1)) * (chartWidth - chartPadding * 2);
            const scale = key === 'latency' ? maxLatency : maxTraffic;
            const y = chartHeight - chartPadding - (value / scale) * (chartHeight - chartPadding * 2);
            return `${pointIndex === 0 ? 'M' : 'L'} ${x.toFixed(1)} ${y.toFixed(1)}`;
        }).join(' ');
    };

    const stateLabel = (state: string) => (({ online: 'Online', offline: 'Offline', not_linked: 'Not linked', unavailable: 'Unavailable' }) as Record<string, string>)[state] ?? state;
    const formatRate = (bytesPerSecond: number) => {
        const bitsPerSecond = bytesPerSecond * 8;
        if (bitsPerSecond >= 1_000_000) return `${(bitsPerSecond / 1_000_000).toFixed(2)} Mbps`;
        if (bitsPerSecond >= 1_000) return `${(bitsPerSecond / 1_000).toFixed(1)} kbps`;
        return `${Math.round(bitsPerSecond)} bps`;
    };
    const formatBytes = (bytes: number) => {
        if (bytes < 1_000_000) return `${(bytes / 1_000).toFixed(1)} KB`;
        if (bytes < 1_000_000_000) return `${(bytes / 1_000_000).toFixed(2)} GB`;
        return `${(bytes / 1_000_000_000).toFixed(2)} TB`;
    };
    const formatDuration = (seconds: number) => {
        const days = Math.floor(seconds / 86_400);
        const hours = Math.floor((seconds % 86_400) / 3_600);
        const minutes = Math.floor((seconds % 3_600) / 60);
        if (days > 0) return `${days}d ${hours}h`;
        if (hours > 0) return `${hours}h ${minutes}m`;
        return `${minutes}m`;
    };
    const formatDate = (value?: string | null) => value ? new Date(value).toLocaleString() : '—';
    const money = (value: string | number) => new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(Number(value));

    onMount(() => {
        let previous: MonitoringData['mikrotik'] | null = null;
        let previousAt = 0;

        async function refreshMonitoring() {
            try {
                const response = await fetch(`/customers/${customer.id}/monitoring`, { headers: { Accept: 'application/json' } });
                if (!response.ok) throw new Error('Monitoring request failed.');

                const next = await response.json() as MonitoringData;
                const now = performance.now();
                if (previous?.state === 'online' && next.mikrotik.state === 'online' && previous.session_id === next.mikrotik.session_id && now > previousAt) {
                    const seconds = (now - previousAt) / 1000;
                    traffic = {
                        upload: Math.max(0, next.mikrotik.upload_bytes - previous.upload_bytes) / seconds,
                        download: Math.max(0, next.mikrotik.download_bytes - previous.download_bytes) / seconds,
                    };
                    trafficHistory = [...trafficHistory, {
                        upload: traffic.upload * 8 / 1_000_000,
                        download: traffic.download * 8 / 1_000_000,
                        latency: next.mikrotik.latency_ms ?? null,
                    }].slice(-30);
                } else {
                    traffic = { upload: 0, download: 0 };
                    trafficHistory = [];
                }

                previous = next.mikrotik;
                previousAt = now;
                monitoring = next;
                monitoringUnavailable = false;
            } catch {
                monitoringUnavailable = true;
            }
        }

        const interval = window.setInterval(() => void refreshMonitoring(), 5000);
        void refreshMonitoring();

        return () => window.clearInterval(interval);
    });
</script>

<AppLayout title="Customer details">
    <div class="flex flex-wrap justify-end gap-2">
        <Button href="/customers" variant="outline">Back to customers</Button>
        <Button onclick={() => router.post(`/customers/${customer.id}/suspension`)} variant="outline">{customer.manual_suspended_at ? 'Resume service' : 'Suspend service'}</Button>
        <Button href={`/customers/${customer.id}/edit`}>Edit customer</Button>
    </div>

    <section class="grid gap-6 xl:grid-cols-[minmax(0,0.9fr)_minmax(0,1.4fr)]">
        <Card class="border-border/70 shadow-sm">
            <CardHeader class="flex-row items-start justify-between gap-4">
                <div class="min-w-0">
                    <CardTitle class="truncate">{customer.name}</CardTitle>
                    <CardDescription class="mt-1">{customer.phone} · RT {customer.rt}/RW {customer.rw}</CardDescription>
                </div>
                {#if customer.manual_suspended_at || customer.suspended_at}
                    <Badge variant="destructive">Suspended</Badge>
                {:else}
                    <Badge variant="secondary">Active</Badge>
                {/if}
            </CardHeader>
            <CardContent class="grid gap-5 sm:grid-cols-2">
                <div><p class="text-xs font-medium uppercase text-muted-foreground">Address</p><p class="mt-1 text-sm">{customer.address}</p></div>
                <div><p class="text-xs font-medium uppercase text-muted-foreground">RADIUS account</p><p class="mt-1 text-sm">{customer.radius_check?.username ?? 'Not linked'}</p></div>
                <div><p class="text-xs font-medium uppercase text-muted-foreground">Subscription</p><p class="mt-1 text-sm">{customer.subscription?.name ?? 'No subscription'}</p></div>
                <div><p class="text-xs font-medium uppercase text-muted-foreground">Monthly price</p><p class="mt-1 text-sm">{customer.subscription ? money(customer.subscription.price) : '—'}</p></div>
            </CardContent>
        </Card>

        <section aria-label="Live network widgets" class="grid gap-4">
            <div class="flex flex-wrap items-center justify-between gap-3">
                <div>
                    <h2 class="text-lg font-semibold tracking-tight">Live network</h2>
                    <p class="text-sm text-muted-foreground">Traffic and app-side ping, refreshed every 5 seconds.</p>
                </div>
                {#if monitoring}
                    <div class="flex flex-wrap gap-2">
                        <Badge variant={monitoring.radius.state === 'online' ? 'secondary' : monitoring.radius.state === 'unavailable' ? 'destructive' : 'outline'}>RADIUS {stateLabel(monitoring.radius.state)}</Badge>
                        <Badge variant={monitoring.mikrotik.state === 'online' ? 'secondary' : monitoring.mikrotik.state === 'unavailable' ? 'destructive' : 'outline'}>PPP {stateLabel(monitoring.mikrotik.state)}</Badge>
                    </div>
                {/if}
            </div>
            {#if monitoringUnavailable}<p class="text-sm text-destructive">Live monitoring is unavailable. Check the RADIUS and MikroTik connection settings.</p>{/if}
            {#if !customer.radius_id}<p class="text-sm text-muted-foreground">Link a RADIUS account to monitor this customer.</p>{/if}
            {#if monitoring}
                <div class="grid gap-4 md:grid-cols-3">
                    <Card class="border-border/70 shadow-sm">
                        <CardHeader class="pb-2"><CardDescription>Download</CardDescription></CardHeader>
                        <CardContent><p class="text-3xl font-semibold tabular-nums tracking-tight text-primary">{monitoring.mikrotik.state === 'online' ? formatRate(traffic.download) : '—'}</p><p class="mt-1 text-xs text-muted-foreground">Current throughput</p></CardContent>
                    </Card>
                    <Card class="border-border/70 shadow-sm">
                        <CardHeader class="pb-2"><CardDescription>Upload</CardDescription></CardHeader>
                        <CardContent><p class="text-3xl font-semibold tabular-nums tracking-tight text-primary">{monitoring.mikrotik.state === 'online' ? formatRate(traffic.upload) : '—'}</p><p class="mt-1 text-xs text-muted-foreground">Current throughput</p></CardContent>
                    </Card>
                    <Card class="border-border/70 shadow-sm">
                        <CardHeader class="pb-2"><CardDescription>Assigned IP address and latency</CardDescription></CardHeader>
                        <CardContent class="grid gap-3 sm:grid-cols-2 md:grid-cols-1 lg:grid-cols-2">
                            <div><p class="text-xs text-muted-foreground">Assigned IP</p><p class="mt-1 font-medium tabular-nums">{monitoring.mikrotik.state === 'online' ? monitoring.mikrotik.address ?? '—' : '—'}</p></div>
                            <div><p class="text-xs text-muted-foreground">Latency</p><p class="mt-1 font-medium tabular-nums text-primary">{monitoring.mikrotik.state !== 'online' ? '—' : monitoring.mikrotik.latency_ms != null ? `${monitoring.mikrotik.latency_ms.toFixed(1)} ms` : 'No reply'}</p></div>
                        </CardContent>
                    </Card>
                </div>
                <Card class="border-border/70 shadow-sm">
                    <CardHeader class="pb-2">
                        <CardTitle class="text-base">Network activity</CardTitle>
                        <CardDescription>Recent throughput and ping · last 2.5 minutes</CardDescription>
                    </CardHeader>
                    <CardContent>
                        <div class="mb-3 flex flex-wrap gap-x-4 gap-y-1 text-xs text-muted-foreground" aria-label="Chart legend">
                            <span class="flex items-center gap-1.5"><span class="size-2 rounded-full bg-primary"></span>Download (Mbps)</span>
                            <span class="flex items-center gap-1.5"><span class="size-2 rounded-full bg-emerald-500"></span>Upload (Mbps)</span>
                            <span class="flex items-center gap-1.5"><span class="size-2 rounded-full bg-amber-500"></span>Latency (ms)</span>
                        </div>
                        <div class="w-full overflow-hidden" role="img" aria-label="Line chart showing download, upload, and latency over recent monitoring samples">
                            <svg viewBox={`0 0 ${chartWidth} ${chartHeight}`} class="h-40 w-full overflow-visible" preserveAspectRatio="none">
                                <line x1="0" y1={chartHeight - chartPadding} x2={chartWidth} y2={chartHeight - chartPadding} class="stroke-border" stroke-width="1" />
                                <line x1="0" y1={chartHeight / 2} x2={chartWidth} y2={chartHeight / 2} class="stroke-border/60" stroke-width="1" stroke-dasharray="3 5" />
                                <path d={chartPath('download')} fill="none" class="stroke-primary" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" />
                                <path d={chartPath('upload')} fill="none" class="stroke-emerald-500" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" />
                                <path d={chartPath('latency')} fill="none" class="stroke-amber-500" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" stroke-dasharray="5 4" />
                            </svg>
                        </div>
                        {#if trafficHistory.length < 2}
                            <p class="mt-2 text-center text-xs text-muted-foreground">Collecting samples… the graph appears after the next refresh.</p>
                        {:else}
                            <div class="mt-1 flex justify-between text-xs text-muted-foreground"><span>0 Mbps · 0 ms</span><span>{maxTraffic.toFixed(1)} Mbps · {maxLatency.toFixed(0)} ms</span></div>
                        {/if}
                    </CardContent>
                </Card>
                <div class="flex flex-wrap gap-x-5 gap-y-1 text-sm text-muted-foreground">
                    <span>PPP uptime: {monitoring.mikrotik.uptime ?? '—'}</span>
                    <span>RADIUS last update: {formatDate(monitoring.radius.last_accounting_at)}</span>
                </div>
            {:else}
                <p class="text-sm text-muted-foreground">Loading network status…</p>
            {/if}
        </section>
    </section>

    <Card class="border-border/70 shadow-sm">
        <CardHeader>
            <CardTitle>Connection history</CardTitle>
            <CardDescription>Recent RADIUS accounting sessions for {customer.radius_check?.username ?? 'this customer'}.</CardDescription>
        </CardHeader>
        <CardContent>
            {#if connectionHistoryUnavailable}
                <p class="text-sm text-destructive">RADIUS connection history could not be loaded.</p>
            {:else if !customer.radius_id}
                <p class="text-sm text-muted-foreground">Link a RADIUS account to see connection history.</p>
            {:else if connectionHistory.length === 0}
                <p class="text-sm text-muted-foreground">No RADIUS accounting sessions were found.</p>
            {:else}
                <div class="overflow-x-auto">
                    <table class="w-full min-w-[760px] text-left text-sm">
                        <thead class="border-b text-xs uppercase text-muted-foreground">
                            <tr><th class="py-3 pr-4">Status</th><th class="py-3 pr-4">Started</th><th class="py-3 pr-4">Ended</th><th class="py-3 pr-4">IP address</th><th class="py-3 pr-4">Duration</th><th class="py-3 pr-4">Upload</th><th class="py-3">Download</th></tr>
                        </thead>
                        <tbody>
                            {#each connectionHistory as connection (connection.session_id)}
                                <tr class="border-b last:border-0">
                                    <td class="py-3 pr-4"><Badge variant={connection.stopped_at ? 'outline' : 'secondary'}>{connection.stopped_at ? 'Ended' : 'Active'}</Badge></td>
                                    <td class="py-3 pr-4">{formatDate(connection.started_at)}</td>
                                    <td class="py-3 pr-4">{formatDate(connection.stopped_at)}</td>
                                    <td class="py-3 pr-4">{connection.address ?? '—'}</td>
                                    <td class="py-3 pr-4">{formatDuration(connection.duration)}</td>
                                    <td class="py-3 pr-4">{formatBytes(connection.upload_bytes)}</td>
                                    <td class="py-3">{formatBytes(connection.download_bytes)}</td>
                                </tr>
                            {/each}
                        </tbody>
                    </table>
                </div>
            {/if}
        </CardContent>
    </Card>

    <Card class="border-border/70 shadow-sm">
        <CardHeader>
            <CardTitle>Invoices</CardTitle>
            <CardDescription>Billing history for this customer.</CardDescription>
        </CardHeader>
        <CardContent class="overflow-x-auto">
            <table class="w-full min-w-[640px] text-left text-sm">
                <thead class="border-b text-xs uppercase text-muted-foreground"><tr><th class="py-3">Invoice</th><th>Period</th><th>Amount</th><th>Balance</th><th>Due</th></tr></thead>
                <tbody>
                    {#each invoices as invoice}
                        <tr class="border-b last:border-0"><td class="py-3"><Link href={`/billing/invoices/${invoice.id}`} class="font-medium text-primary hover:underline">{invoice.invoice_number}</Link></td><td>{invoice.billing_period}</td><td>{money(invoice.amount)}</td><td>{money(invoice.balance)}</td><td>{invoice.due_at}</td></tr>
                    {:else}
                        <tr><td colspan="5" class="py-10 text-center text-muted-foreground">No invoices yet.</td></tr>
                    {/each}
                </tbody>
            </table>
        </CardContent>
    </Card>
</AppLayout>

