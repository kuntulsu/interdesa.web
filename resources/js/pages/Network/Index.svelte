<script lang="ts">
    import { router, useForm } from '@inertiajs/svelte';
    import AppLayout from '../../layouts/AppLayout.svelte';
    import CoordinatePicker from '../../components/CoordinatePicker.svelte';
    import NetworkMap from '../../components/NetworkMap.svelte';
    import { Button } from '$lib/components/ui/button';
    import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '$lib/components/ui/card';
    import { Input } from '$lib/components/ui/input';
    import BoxesIcon from '@lucide/svelte/icons/boxes';
    import CableIcon from '@lucide/svelte/icons/cable';
    import GitBranchIcon from '@lucide/svelte/icons/git-branch';
    import RouterIcon from '@lucide/svelte/icons/router';

    type SFP = { id: number; code: string; name: string; device_name: string | null; port_name: string | null; latitude: number | null; longitude: number | null; notes: string | null };
    type ODC = { id: number; code: string; name: string; parent_sfp_id: number | null; parent_odc_id: number | null; latitude: number | null; longitude: number | null; port_capacity: number | null; address: string | null; notes: string | null };
    type ODP = { id: number; code: string; name: string; sfp_id: number | null; odc_id: number | null; splitter_ratio: string | null; latitude: number | null; longitude: number | null; port_capacity: number | null; address: string | null; notes: string | null };
    type Customer = { id: number; name: string; address: string; odp_id: number | null; odp_port: string | null; latitude: number | null; longitude: number | null; online: boolean | null };
    type Link = { id: number; name: string; from_sfp_id: number | null; from_odc_id: number | null; from_odp_id: number | null; from_customer_id: number | null; to_sfp_id: number | null; to_odc_id: number | null; to_odp_id: number | null; to_customer_id: number | null; geometry: string };
    type MapLink = { id: number; name: string; geometry: string; kind?: 'manual' | 'parent' | 'customer' };
    type Health = 'online' | 'mixed' | 'offline' | 'unknown';
    type TreeRow = { depth: number; label: string; type: string; health: Health; availability?: string };

    let { sfps, odcs, odps, customers, links, status, radius_status_available }: { sfps: SFP[]; odcs: ODC[]; odps: ODP[]; customers: Customer[]; links: Link[]; status?: string; radius_status_available: boolean } = $props();
    let view = $state<'hierarchy' | 'map'>('hierarchy');
    let drawing = $state(false);
    let geometry = $state<{ type: 'LineString'; coordinates: [number, number][] }>({ type: 'LineString', coordinates: [] });
    let fromSelection = $state('');
    let toSelection = $state('');

    const sfpForm = useForm(() => ({ id: null as number | null, kind: 'sfp', code: '', name: '', device_name: '', port_name: '', latitude: null as number | null, longitude: null as number | null, notes: '' }));
    const odcForm = useForm(() => ({ id: null as number | null, kind: 'odc', code: '', name: '', parent_sfp_id: null as number | null, parent_odc_id: null as number | null, latitude: null as number | null, longitude: null as number | null, port_capacity: null as number | null, address: '', notes: '' }));
    const odpForm = useForm(() => ({ id: null as number | null, kind: 'odp', code: '', name: '', sfp_id: null as number | null, odc_id: null as number | null, latitude: null as number | null, longitude: null as number | null, port_capacity: null as number | null, splitter_ratio: '', address: '', notes: '' }));
    const linkForm = useForm(() => ({ name: '', from: { type: 'sfp', id: 0 }, to: { type: 'odc', id: 0 }, geometry: { type: 'LineString' as const, coordinates: [] as [number, number][] }, notes: '' }));

    const odcPortUsage = (odc: ODC) => odcs.filter((child) => child.parent_odc_id === odc.id).length + odps.filter((odp) => odp.odc_id === odc.id).length;
    const nodes = $derived([
        ...sfps.map((n) => ({ type: 'sfp' as const, id: n.id, code: n.code, name: n.name, latitude: n.latitude, longitude: n.longitude })),
        ...odcs.map((n) => {
            const assigned = odcPortUsage(n);
            const availability = n.port_capacity === null ? `${assigned} assigned` : `${assigned}/${n.port_capacity} used · ${Math.max(n.port_capacity - assigned, 0)} available`;
            return { type: 'odc' as const, id: n.id, code: n.code, name: n.name, latitude: n.latitude, longitude: n.longitude, detail: `Ports: ${availability}` };
        }),
        ...odps.map((n) => {
            const assigned = customers.filter((customer) => customer.odp_id === n.id).length;
            const availability = n.port_capacity === null ? `${assigned} assigned` : `${assigned}/${n.port_capacity} used · ${Math.max(n.port_capacity - assigned, 0)} available`;
            return { type: 'odp' as const, id: n.id, code: n.code, name: n.name, latitude: n.latitude, longitude: n.longitude, detail: `Ports: ${availability}` };
        }),
        ...customers.map((n) => ({ type: 'customer' as const, id: n.id, code: n.name, name: n.name, latitude: n.latitude, longitude: n.longitude })),
    ]);
    const endpointOptions = $derived(nodes.map((node) => ({ value: `${node.type}:${node.id}`, label: `${node.type.toUpperCase()} · ${node.code} · ${node.name}` })));
    const selectedStart = $derived(nodes.find((node) => `${node.type}:${node.id}` === fromSelection));
    const selectedFinish = $derived(nodes.find((node) => `${node.type}:${node.id}` === toSelection));
    const mapLinks = $derived.by(() => {
        const automatic: MapLink[] = [];
        for (const odp of odps) {
            if (odp.odc_id === null || odp.latitude === null || odp.longitude === null) continue;
            const parent = odcs.find((odc) => odc.id === odp.odc_id);
            if (!parent || parent.latitude === null || parent.longitude === null) continue;
            automatic.push({
                id: -odp.id,
                name: `${parent.code} → ${odp.code}`,
                kind: 'parent',
                geometry: JSON.stringify({ type: 'LineString', coordinates: [[parent.longitude, parent.latitude], [odp.longitude, odp.latitude]] }),
            });
        }
        for (const customer of customers) {
            if (customer.odp_id === null || customer.latitude === null || customer.longitude === null) continue;
            const parent = odps.find((odp) => odp.id === customer.odp_id);
            if (!parent || parent.latitude === null || parent.longitude === null) continue;
            automatic.push({
                id: -1_000_000 - customer.id,
                name: `${parent.code} → ${customer.name}`,
                kind: 'customer',
                geometry: JSON.stringify({ type: 'LineString', coordinates: [[parent.longitude, parent.latitude], [customer.longitude, customer.latitude]] }),
            });
        }
        return [...links.map((link) => ({ ...link, kind: 'manual' as const })), ...automatic];
    });
    const hierarchy = $derived.by(() => {
        const rows: TreeRow[] = [];
        const aggregate = (health: Health[]): Health => {
            if (health.length === 0) return 'unknown';
            if (health.every((value) => value === 'online')) return 'online';
            if (health.every((value) => value === 'offline')) return 'offline';
            if (health.some((value) => value === 'online' || value === 'offline' || value === 'mixed')) return 'mixed';
            return 'unknown';
        };
        const customerHealth = (customer: Customer): Health => customer.online === null ? 'unknown' : customer.online ? 'online' : 'offline';
        const addODP = (odp: ODP, depth: number): Health => {
            const assigned = customers.filter((customer) => customer.odp_id === odp.id).length;
            const row: TreeRow = { depth, label: `${odp.code} · ${odp.name}${odp.splitter_ratio ? ` · ${odp.splitter_ratio}` : ''}`, type: 'ODP', health: 'unknown', availability: odp.port_capacity === null ? `${assigned} assigned` : `${assigned}/${odp.port_capacity}` };
            rows.push(row);
            const childHealth = customers.filter((customer) => customer.odp_id === odp.id).map((customer) => {
                const health = customerHealth(customer);
                rows.push({ depth: depth + 1, label: customer.name, type: 'Customer', health });
                return health;
            });
            row.health = aggregate(childHealth);
            return row.health;
        };
        const addODC = (odc: ODC, depth: number): Health => {
            const assigned = odcPortUsage(odc);
            const row: TreeRow = { depth, label: `${odc.code} · ${odc.name}`, type: 'ODC', health: 'unknown', availability: odc.port_capacity === null ? `${assigned} assigned` : `${assigned}/${odc.port_capacity}` };
            rows.push(row);
            const childHealth = odcs.filter((child) => child.parent_odc_id === odc.id).map((child) => addODC(child, depth + 1));
            childHealth.push(...odps.filter((odp) => odp.odc_id === odc.id).map((odp) => addODP(odp, depth + 1)));
            row.health = aggregate(childHealth);
            return row.health;
        };
        for (const sfp of sfps) {
            const row: TreeRow = { depth: 0, label: `${sfp.code} · ${sfp.name}${sfp.port_name ? ` · ${sfp.port_name}` : ''}`, type: 'SFP', health: 'unknown' };
            rows.push(row);
            const childHealth = odcs.filter((odc) => odc.parent_sfp_id === sfp.id).map((odc) => addODC(odc, 1));
            childHealth.push(...odps.filter((odp) => odp.sfp_id === sfp.id).map((odp) => addODP(odp, 1)));
            row.health = aggregate(childHealth);
        }
        return rows;
    });
    const healthClasses: Record<Health, string> = {
        online: 'border-green-300 bg-green-100 text-green-950',
        mixed: 'border-yellow-300 bg-yellow-100 text-yellow-950',
        offline: 'border-red-300 bg-red-100 text-red-950',
        unknown: 'border-muted bg-muted/50 text-muted-foreground',
    };
    const healthLabels: Record<Health, string> = { online: 'Online', mixed: 'Mixed', offline: 'Offline', unknown: 'Unknown' };

    function submitLink(event: SubmitEvent) {
        event.preventDefault();
        const [fromType, fromID] = fromSelection.split(':');
        const [toType, toID] = toSelection.split(':');
        if (!fromType || !toType || geometry.coordinates.length < 2) return;
        const start = nodes.find((node) => node.type === fromType && node.id === Number(fromID));
        const finish = nodes.find((node) => node.type === toType && node.id === Number(toID));
        if (!start || !finish || start.latitude === null || start.longitude === null || finish.latitude === null || finish.longitude === null) return;
        linkForm.from = { type: fromType, id: Number(fromID) };
        linkForm.to = { type: toType, id: Number(toID) };
        linkForm.geometry = { type: 'LineString', coordinates: [[start.longitude, start.latitude], ...geometry.coordinates, [finish.longitude, finish.latitude]] };
        linkForm.post('/network/links', { onSuccess: () => { drawing = false; geometry = { type: 'LineString', coordinates: [] }; linkForm.reset(); } });
    }
    function submitSFP(event: SubmitEvent) { event.preventDefault(); sfpForm.post('/network/nodes', { onSuccess: () => sfpForm.reset() }); }
    function submitODC(event: SubmitEvent) { event.preventDefault(); odcForm.post('/network/nodes', { onSuccess: () => odcForm.reset() }); }
    function submitODP(event: SubmitEvent) { event.preventDefault(); odpForm.post('/network/nodes', { onSuccess: () => odpForm.reset() }); }
    function editSFP(node: SFP) { Object.assign(sfpForm, { id: node.id, code: node.code, name: node.name, device_name: node.device_name ?? '', port_name: node.port_name ?? '', latitude: node.latitude, longitude: node.longitude, notes: node.notes ?? '' }); }
    function editODC(node: ODC) { Object.assign(odcForm, { id: node.id, code: node.code, name: node.name, parent_sfp_id: node.parent_sfp_id, parent_odc_id: node.parent_odc_id, latitude: node.latitude, longitude: node.longitude, port_capacity: node.port_capacity, address: node.address ?? '', notes: node.notes ?? '' }); }
    function editODP(node: ODP) { Object.assign(odpForm, { id: node.id, code: node.code, name: node.name, sfp_id: node.sfp_id, odc_id: node.odc_id, latitude: node.latitude, longitude: node.longitude, splitter_ratio: node.splitter_ratio ?? '', port_capacity: node.port_capacity, address: node.address ?? '', notes: node.notes ?? '' }); }
    function removeNode(type: 'sfp' | 'odc' | 'odp', id: number) { if (window.confirm(`Delete this ${type.toUpperCase()}? Nodes or paths that still reference it must be removed first.`)) router.delete(`/network/${type}s/${id}`); }
</script>

<AppLayout title="Network">
    {#if status}<p role="status" class="rounded-md border border-green-200 bg-green-50 px-4 py-3 text-sm text-green-900">{status}</p>{/if}
    <div class="mb-5 grid grid-cols-2 gap-3 lg:grid-cols-4">
        <div class="flex items-center gap-3 rounded-xl border bg-card p-4"><div class="rounded-lg bg-violet-500/10 p-2.5 text-violet-600"><RouterIcon class="size-5" /></div><div><p class="text-xs uppercase tracking-wide text-muted-foreground">SFP nodes</p><p class="text-2xl font-semibold">{sfps.length}</p></div></div>
        <div class="flex items-center gap-3 rounded-xl border bg-card p-4"><div class="rounded-lg bg-blue-500/10 p-2.5 text-blue-600"><BoxesIcon class="size-5" /></div><div><p class="text-xs uppercase tracking-wide text-muted-foreground">ODC cabinets</p><p class="text-2xl font-semibold">{odcs.length}</p></div></div>
        <div class="flex items-center gap-3 rounded-xl border bg-card p-4"><div class="rounded-lg bg-cyan-500/10 p-2.5 text-cyan-600"><GitBranchIcon class="size-5" /></div><div><p class="text-xs uppercase tracking-wide text-muted-foreground">ODP terminals</p><p class="text-2xl font-semibold">{odps.length}</p></div></div>
        <div class="flex items-center gap-3 rounded-xl border bg-card p-4"><div class="rounded-lg bg-orange-500/10 p-2.5 text-orange-600"><CableIcon class="size-5" /></div><div><p class="text-xs uppercase tracking-wide text-muted-foreground">Cable paths</p><p class="text-2xl font-semibold">{links.length}</p></div></div>
    </div>
    <div class="grid items-start gap-5 xl:grid-cols-[minmax(0,1.7fr)_minmax(340px,1fr)]">
    <div class="grid gap-4">
    <div class="flex flex-wrap gap-2"><Button variant={view === 'hierarchy' ? 'default' : 'outline'} onclick={() => (view = 'hierarchy')}>Hierarchy</Button><Button variant={view === 'map' ? 'default' : 'outline'} onclick={() => (view = 'map')}>Map</Button></div>
    {#if view === 'hierarchy'}
        <Card class="border-border/70 border-l-4 border-l-primary shadow-md"><CardHeader><CardTitle>Live network operations</CardTitle><CardDescription>Connections from SFP through ODC and ODP to customers.</CardDescription></CardHeader><CardContent>
            {#if !radius_status_available}<p class="mb-3 rounded-md border border-yellow-300 bg-yellow-100 px-3 py-2 text-sm text-yellow-950">RADIUS is unavailable; customer connection status cannot be checked.</p>{/if}
            <div class="grid gap-2">{#each hierarchy as row}<div class={`flex items-center gap-3 rounded-md border px-3 py-2 text-sm ${healthClasses[row.health]}`} style={`margin-left: ${row.depth * 24}px`}><span class="w-20 text-xs font-semibold">{row.type}</span><span>{row.label}</span>{#if row.availability}<span class="rounded-full border border-current/20 bg-background/70 px-2 py-0.5 text-xs font-semibold tabular-nums">{row.availability}</span>{/if}<span class="ml-auto text-xs font-semibold">{healthLabels[row.health]}</span></div>{:else}<p class="text-sm text-muted-foreground">No network nodes yet.</p>{/each}</div>
        </CardContent></Card>
    {:else}
        <Card class="border-border/70 shadow-md ring-1 ring-primary/20"><CardHeader><CardTitle>Network command map</CardTitle><CardDescription>Click the map to draw cable paths. Two or more points are required.</CardDescription></CardHeader><CardContent class="grid gap-5">
            {#key JSON.stringify([nodes, mapLinks, fromSelection, toSelection])}<NetworkMap {nodes} links={mapLinks} {drawing} startNode={selectedStart} endNode={selectedFinish} onGeometryChange={(next) => (geometry = next)} />{/key}
            <div class="flex flex-wrap gap-x-5 gap-y-2 text-xs text-muted-foreground" aria-label="Map connection legend">
                <span class="flex items-center gap-2"><span class="h-0.5 w-5 bg-blue-600"></span>ODC to ODP</span>
                <span class="flex items-center gap-2"><span class="h-0.5 w-5 border-t-2 border-dashed border-green-600"></span>ODP to customer</span>
                <span class="flex items-center gap-2"><span class="h-0.5 w-5 bg-orange-500"></span>Manual cable path</span>
            </div>
            <form onsubmit={submitLink} class="grid gap-3 rounded-md border p-4 sm:grid-cols-2">
                <label class="grid gap-1.5 text-sm font-medium">Path name<div><Input id="path-name" bind:value={linkForm.name} required /></div>{#if linkForm.errors.name}<span class="text-sm font-normal text-destructive">{linkForm.errors.name}</span>{/if}</label>
                <label class="grid gap-1.5 text-sm font-medium">Starting node<select id="path-start" class="h-9 rounded-md border bg-background px-3 text-sm font-normal" bind:value={fromSelection}><option value="">Choose a starting node</option>{#each endpointOptions as option}<option value={option.value}>{option.label}</option>{/each}</select></label>
                <label class="grid gap-1.5 text-sm font-medium">Ending node<select id="path-end" class="h-9 rounded-md border bg-background px-3 text-sm font-normal" bind:value={toSelection}><option value="">Choose an ending node</option>{#each endpointOptions as option}<option value={option.value}>{option.label}</option>{/each}</select></label>
                {#if (fromSelection && (!selectedStart || selectedStart.latitude === null || selectedStart.longitude === null)) || (toSelection && (!selectedFinish || selectedFinish.latitude === null || selectedFinish.longitude === null))}<p class="text-sm text-destructive sm:col-span-2">Set map coordinates for both selected nodes before creating a path.</p>{/if}
                {#if linkForm.errors.from || linkForm.errors.to || linkForm.errors.geometry}<p class="text-sm text-destructive sm:col-span-2">{linkForm.errors.from ?? linkForm.errors.to ?? linkForm.errors.geometry}</p>{/if}
                <div class="flex items-center gap-2"><Button type="button" variant="outline" onclick={() => { drawing = !drawing; geometry = { type: 'LineString', coordinates: [] }; }}>{drawing ? 'Stop drawing' : 'Draw cable route'}</Button><span class="text-xs text-muted-foreground">{geometry.coordinates.length} route points</span><Button type="submit" disabled={linkForm.processing || geometry.coordinates.length < 2}>Save path</Button></div>
            </form>
            <div class="grid gap-2">{#each links as link}<div class="flex items-center justify-between rounded-md border px-3 py-2 text-sm"><span>{link.name}</span><Button variant="outline" size="sm" onclick={() => router.delete(`/network/links/${link.id}`)}>Delete</Button></div>{/each}</div>
        </CardContent></Card>
    {/if}
    </div>

    <div class="grid grid-cols-1 gap-5">
        <Card class="border-primary/30 shadow-md"><CardHeader><CardTitle>{sfpForm.id ? 'Edit SFP' : 'Register SFP'}</CardTitle><CardDescription>Root node for the network hierarchy.</CardDescription></CardHeader><CardContent><form class="grid gap-3" onsubmit={submitSFP}><label class="grid gap-1.5 text-sm font-medium">Code<Input id="sfp-code" bind:value={sfpForm.code} required /></label><label class="grid gap-1.5 text-sm font-medium">Name<Input id="sfp-name" bind:value={sfpForm.name} required /></label><label class="grid gap-1.5 text-sm font-medium">Device<Input id="net-device" bind:value={sfpForm.device_name} /></label><label class="grid gap-1.5 text-sm font-medium">Port<Input id="net-port" bind:value={sfpForm.port_name} /></label><label class="grid gap-1.5 text-sm font-medium">Notes<Input id="sfp-notes" bind:value={sfpForm.notes} /></label><div class="grid gap-1.5 text-sm font-medium"><span>Coordinates</span><CoordinatePicker latitude={sfpForm.latitude} longitude={sfpForm.longitude} onChange={(lat, lng) => { sfpForm.latitude = lat; sfpForm.longitude = lng; }} /></div><Button type="submit" disabled={sfpForm.processing}>{sfpForm.id ? 'Update SFP' : 'Save SFP'}</Button></form><div class="mt-4 grid gap-1">{#each sfps as node}<div class="flex items-center gap-2"><button type="button" class="flex-1 rounded border px-2 py-1 text-left text-xs" onclick={() => editSFP(node)}>{node.code} · {node.name}</button><Button variant="outline" size="sm" onclick={() => removeNode('sfp', node.id)}>Delete</Button></div>{/each}</div></CardContent></Card>
        <Card class="border-primary/30 shadow-md"><CardHeader><CardTitle>{odcForm.id ? 'Edit ODC' : 'Register ODC'}</CardTitle><CardDescription>Choose one parent: SFP for a root ODC or ODC for a nested ODC.</CardDescription></CardHeader><CardContent><form class="grid gap-3" onsubmit={submitODC}><label class="grid gap-1.5 text-sm font-medium">Code<Input id="odc-code" bind:value={odcForm.code} required /></label><label class="grid gap-1.5 text-sm font-medium">Name<Input id="odc-name" bind:value={odcForm.name} required /></label><label class="grid gap-1.5 text-sm font-medium">Parent SFP<select class="h-9 rounded-md border bg-background px-3 text-sm font-normal" bind:value={odcForm.parent_sfp_id} onchange={() => (odcForm.parent_odc_id = null)}><option value={null}>Parent SFP</option>{#each sfps as sfp}<option value={sfp.id}>{sfp.code} · {sfp.name}</option>{/each}</select></label><label class="grid gap-1.5 text-sm font-medium">Parent ODC<select class="h-9 rounded-md border bg-background px-3 text-sm font-normal" bind:value={odcForm.parent_odc_id} onchange={() => (odcForm.parent_sfp_id = null)}><option value={null}>Parent ODC</option>{#each odcs.filter((node) => node.id !== odcForm.id) as odc}<option value={odc.id}>{odc.code} · {odc.name}</option>{/each}</select></label><label class="grid gap-1.5 text-sm font-medium">Port capacity<Input id="odc-port-capacity" type="number" bind:value={odcForm.port_capacity} /></label><label class="grid gap-1.5 text-sm font-medium">Address<Input id="odc-address" bind:value={odcForm.address} /></label><label class="grid gap-1.5 text-sm font-medium">Notes<Input id="odc-notes" bind:value={odcForm.notes} /></label><div class="grid gap-1.5 text-sm font-medium"><span>Coordinates</span><CoordinatePicker latitude={odcForm.latitude} longitude={odcForm.longitude} onChange={(lat, lng) => { odcForm.latitude = lat; odcForm.longitude = lng; }} /></div><Button type="submit" disabled={odcForm.processing}>{odcForm.id ? 'Update ODC' : 'Save ODC'}</Button></form><div class="mt-4 grid gap-1">{#each odcs as node}<div class="flex items-center gap-2"><button type="button" class="flex-1 rounded border px-2 py-1 text-left text-xs" onclick={() => editODC(node)}>{node.code} · {node.name}</button><Button variant="outline" size="sm" onclick={() => removeNode('odc', node.id)}>Delete</Button></div>{/each}</div></CardContent></Card>
        <Card class="border-primary/30 shadow-md"><CardHeader><CardTitle>{odpForm.id ? 'Edit ODP' : 'Register ODP'}</CardTitle><CardDescription>Connect to an ODC or directly to an SFP for ratio-based networks.</CardDescription></CardHeader><CardContent><form class="grid gap-3" onsubmit={submitODP}><label class="grid gap-1.5 text-sm font-medium">Code<Input id="odp-code" bind:value={odpForm.code} required /></label><label class="grid gap-1.5 text-sm font-medium">Name<Input id="odp-name" bind:value={odpForm.name} required /></label><label class="grid gap-1.5 text-sm font-medium">Parent ODC<select class="h-9 rounded-md border bg-background px-3 text-sm font-normal" bind:value={odpForm.odc_id} onchange={() => (odpForm.sfp_id = null)}><option value={null}>Parent ODC</option>{#each odcs as odc}<option value={odc.id}>{odc.code} · {odc.name}</option>{/each}</select></label><label class="grid gap-1.5 text-sm font-medium">Ratio path · parent SFP<select class="h-9 rounded-md border bg-background px-3 text-sm font-normal" bind:value={odpForm.sfp_id} onchange={() => (odpForm.odc_id = null)}><option value={null}>Ratio path · parent SFP</option>{#each sfps as sfp}<option value={sfp.id}>{sfp.code} · {sfp.name}</option>{/each}</select></label><label class="grid gap-1.5 text-sm font-medium">Splitter ratio (e.g. 1:8)<Input id="net-splitter-ratio-e-g-1-8" bind:value={odpForm.splitter_ratio} /></label><label class="grid gap-1.5 text-sm font-medium">Port capacity<Input id="odp-port-capacity" type="number" bind:value={odpForm.port_capacity} /></label><label class="grid gap-1.5 text-sm font-medium">Address<Input id="odp-address" bind:value={odpForm.address} /></label><label class="grid gap-1.5 text-sm font-medium">Notes<Input id="odp-notes" bind:value={odpForm.notes} /></label><div class="grid gap-1.5 text-sm font-medium"><span>Coordinates</span><CoordinatePicker latitude={odpForm.latitude} longitude={odpForm.longitude} onChange={(lat, lng) => { odpForm.latitude = lat; odpForm.longitude = lng; }} /></div><Button type="submit" disabled={odpForm.processing}>{odpForm.id ? 'Update ODP' : 'Save ODP'}</Button></form><div class="mt-4 grid gap-1">{#each odps as node}<div class="flex items-center gap-2"><button type="button" class="flex-1 rounded border px-2 py-1 text-left text-xs" onclick={() => editODP(node)}>{node.code} · {node.name}</button><Button variant="outline" size="sm" onclick={() => removeNode('odp', node.id)}>Delete</Button></div>{/each}</div></CardContent></Card>
    </div>
    </div>
</AppLayout>
