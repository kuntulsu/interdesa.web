<script lang="ts">
    import { onMount } from 'svelte';

    type Node = { type: 'sfp' | 'odc' | 'odp' | 'customer'; id: number; code: string; name: string; latitude: number | null; longitude: number | null; detail?: string };
    type Link = { id: number; name: string; geometry: string; kind?: 'manual' | 'parent' | 'customer' };
    let { nodes, links, drawing = false, startNode, endNode, onGeometryChange }: { nodes: Node[]; links: Link[]; drawing?: boolean; startNode?: Node; endNode?: Node; onGeometryChange?: (geometry: { type: 'LineString'; coordinates: [number, number][] }) => void } = $props();
    let element: HTMLDivElement;
    let L: typeof import('leaflet');
    let map: import('leaflet').Map | undefined;
    let pathLine: import('leaflet').Polyline | undefined;
    let points: [number, number][] = [];
    const markerSymbols: Record<Node['type'], string> = {
        sfp: '<path d="M18 7v7m0 0-8 7m8-7 8 7"/><circle cx="18" cy="7" r="2.5"/><circle cx="10" cy="22" r="2.5"/><circle cx="26" cy="22" r="2.5"/>',
        odc: '<rect x="9" y="8" width="18" height="20" rx="2"/><path d="M13 13h10M13 18h10M13 23h5"/>',
        odp: '<path d="M18 7v8m0 0-7 7m7-7 7 7"/><circle cx="18" cy="7" r="2.5"/><circle cx="11" cy="22" r="2.5"/><circle cx="25" cy="22" r="2.5"/>',
        customer: '<circle cx="18" cy="12" r="4"/><path d="M9 28c.8-5 4-8 9-8s8.2 3 9 8"/>',
    };

    onMount(() => {
        let disposed = false;
        void import('leaflet').then((module) => {
            if (disposed) return;
            L = module;
            map = L.map(element).setView([-6.2, 106.8], 5);
            L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', { attribution: '&copy; OpenStreetMap contributors', maxZoom: 19 }).addTo(map);
            const positioned = nodes.filter((node) => node.latitude !== null && node.longitude !== null);
            const bounds: import('leaflet').LatLngExpression[] = [];
            for (const node of positioned) {
                const position: [number, number] = [node.latitude!, node.longitude!];
                bounds.push(position);
                const color = node.type === 'sfp' ? '#7c3aed' : node.type === 'odc' ? '#2563eb' : node.type === 'odp' ? '#0891b2' : '#16a34a';
                const popup = document.createElement('div');
                const title = document.createElement('strong');
                title.textContent = node.code;
                const detail = document.createElement('div');
                detail.textContent = `${node.name} · ${node.type.toUpperCase()}`;
                popup.append(title, detail);
                if (node.detail) {
                    const availability = document.createElement('div');
                    availability.textContent = node.detail;
                    popup.append(availability);
                }
                const marker = L.divIcon({
                    className: '',
                    iconSize: [36, 36],
                    iconAnchor: [18, 18],
                    popupAnchor: [0, -18],
                    html: `<div style="display:grid;width:36px;height:36px;place-items:center;background:${color};border:2px solid white;border-radius:${node.type === 'customer' ? '9999px' : node.type === 'odc' ? '8px' : '11px'};${node.type === 'sfp' ? 'clip-path:polygon(25% 0,75% 0,100% 50%,75% 100%,25% 100%,0 50%);' : node.type === 'odp' ? 'clip-path:polygon(50% 0,100% 50%,50% 100%,0 50%);' : ''}box-shadow:0 2px 6px #0005"><svg width="22" height="22" viewBox="0 0 36 36" fill="none" stroke="white" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">${markerSymbols[node.type]}</svg></div>`,
                });
                L.marker(position, { icon: marker }).addTo(map!).bindPopup(popup);
            }
            for (const link of links) {
                try {
                    const routePopup = document.createElement('div');
                    routePopup.textContent = link.kind === 'manual' ? `${link.name} · cable path` : `${link.name} · automatic connection`;
                    const style = link.kind === 'parent'
                        ? { color: '#2563eb', weight: 3, opacity: 0.85 }
                        : link.kind === 'customer'
                            ? { color: '#16a34a', weight: 2, opacity: 0.8, dashArray: '5 6' }
                            : { color: '#f97316', weight: 4 };
                    L.geoJSON(JSON.parse(link.geometry), { style }).addTo(map!).bindPopup(routePopup);
                } catch { /* Ignore malformed legacy paths. */ }
            }
            if (bounds.length > 0) map!.fitBounds(L.latLngBounds(bounds), { padding: [32, 32], maxZoom: 16 });
            map!.on('click', (event: { latlng: { lng: number; lat: number } }) => {
                if (!drawing) return;
                points = [...points, [event.latlng.lng, event.latlng.lat]];
                pathLine?.remove();
                const route: [number, number][] = [];
                if (startNode?.latitude !== null && startNode?.latitude !== undefined && startNode.longitude !== null) route.push([startNode.latitude, startNode.longitude]);
                route.push(...points.map(([lng, lat]) => [lat, lng] as [number, number]));
                if (endNode?.latitude !== null && endNode?.latitude !== undefined && endNode.longitude !== null) route.push([endNode.latitude, endNode.longitude]);
                if (route.length > 1) pathLine = L.polyline(route, { color: '#dc2626', weight: 4 }).addTo(map!);
                onGeometryChange?.({ type: 'LineString', coordinates: points });
            });
        });
        return () => { disposed = true; map?.remove(); map = undefined; };
    });

    $effect(() => {
        if (!drawing && pathLine) {
            pathLine.remove();
            pathLine = undefined;
            points = [];
        }
    });
</script>

<div bind:this={element} class="h-[520px] w-full rounded-md border"></div>
