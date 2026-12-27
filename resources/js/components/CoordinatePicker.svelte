<script lang="ts">
    import { onMount } from 'svelte';

    let { latitude, longitude, onChange }: { latitude: number | null; longitude: number | null; onChange: (latitude: number, longitude: number) => void } = $props();
    let element: HTMLDivElement;
    let map: import('leaflet').Map | undefined;
    let marker: any;
    let leaflet: typeof import('leaflet');
    let ready = $state(false);

    onMount(() => {
        let disposed = false;
        void import('leaflet').then((module) => {
            if (disposed) return;
            leaflet = module;
            map = leaflet.map(element).setView(latitude !== null && longitude !== null ? [latitude, longitude] : [-6.2, 106.8], latitude !== null ? 15 : 5);
            leaflet.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
                attribution: '&copy; OpenStreetMap contributors',
                maxZoom: 19,
            }).addTo(map);
            marker = latitude !== null && longitude !== null ? leaflet.marker([latitude, longitude]).addTo(map) : null;
            ready = true;
            map.on('click', (event) => {
                marker?.remove();
                marker = leaflet.marker(event.latlng).addTo(map!);
                onChange(Number(event.latlng.lat.toFixed(7)), Number(event.latlng.lng.toFixed(7)));
            });
        });
        return () => { disposed = true; map?.remove(); map = undefined; ready = false; };
    });

    $effect(() => {
        if (!ready) return;
        if (latitude !== null && longitude !== null) {
            marker?.remove();
            marker = leaflet.marker([latitude, longitude]).addTo(map!);
            map!.setView([latitude, longitude], 15);
        } else if (marker) {
            marker.remove();
            marker = undefined;
        }
    });
</script>

<div bind:this={element} class="h-64 w-full rounded-md border"></div>
