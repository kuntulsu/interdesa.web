<script lang="ts">
    import { Link, router, usePage } from '@inertiajs/svelte';
    import type { Component } from 'svelte';
    import { Button } from '$lib/components/ui/button';
    import { cn } from '$lib/utils';
    import CreditCardIcon from '@lucide/svelte/icons/credit-card';
    import LayoutDashboardIcon from '@lucide/svelte/icons/layout-dashboard';
    import MenuIcon from '@lucide/svelte/icons/menu';
    import UsersIcon from '@lucide/svelte/icons/users';
    import CableIcon from '@lucide/svelte/icons/cable';
    import XIcon from '@lucide/svelte/icons/x';

    type NavLink = { label: string; href: string; icon: Component };
    let { title, children }: { title: string; children: import('svelte').Snippet } = $props();
    let isSidebarOpen = $state(false);
    const page = usePage();
    const userName = $derived(page.props.auth?.user?.name ?? '');
    const userInitials = $derived(userName.split(/\s+/).filter(Boolean).slice(0, 2).map((part: string) => part[0]).join('').toUpperCase());
    const sections: { label: string; links: NavLink[] }[] = [
        {
            label: 'Workspace',
            links: [
                { label: 'Overview', href: '/dashboard', icon: LayoutDashboardIcon },
                { label: 'Customers', href: '/customers', icon: UsersIcon },
                { label: 'Network', href: '/network', icon: CableIcon },
            ],
        },
        {
            label: 'Management',
            links: [
                { label: 'Subscriptions', href: '/subscriptions', icon: CreditCardIcon },
                { label: 'Billing', href: '/billing', icon: CreditCardIcon },
            ],
        },
    ];

    const isActive = (href: string): boolean => {
        const pathname = page.url;

        return pathname === href || (href !== '/dashboard' && pathname.startsWith(`${href}/`));
    };
</script>

<svelte:head><title>{title} · Interdesa</title></svelte:head>

<div class="min-h-screen bg-muted/30 text-foreground">
    {#if isSidebarOpen}
        <button
            type="button"
            aria-label="Close navigation"
            class="fixed inset-0 z-30 bg-foreground/30 backdrop-blur-[2px] md:hidden print:hidden"
            onclick={() => (isSidebarOpen = false)}
        ></button>
    {/if}

    <aside
        class={cn(
            'fixed inset-y-0 left-0 z-40 flex w-64 flex-col border-r bg-background transition-transform duration-200 md:translate-x-0 print:hidden',
            isSidebarOpen ? 'translate-x-0' : '-translate-x-full',
        )}
    >
        <div class="flex h-16 shrink-0 items-center border-b px-5">
            <Link href="/dashboard" class="flex min-w-0 items-center gap-3" onclick={() => (isSidebarOpen = false)}>
                <img src="/images/interdesa-icon.png" alt="" class="size-9 rounded-lg object-cover" />
                <span class="truncate text-sm font-semibold tracking-tight">Interdesa</span>
            </Link>
        </div>

        <nav aria-label="Main navigation" class="flex flex-1 flex-col gap-7 overflow-y-auto px-3 py-6">
            {#each sections as section}
                <div class="grid gap-2">
                    <p class="px-3 text-xs font-medium text-muted-foreground">{section.label}</p>
                    <div class="grid gap-1">
                        {#each section.links as link}
                            {@const Icon = link.icon}
                            <Link
                                href={link.href}
                                aria-current={isActive(link.href) ? 'page' : undefined}
                                class={cn(
                                    'flex items-center gap-3 rounded-md px-3 py-2 text-sm transition-colors',
                                    isActive(link.href)
                                        ? 'bg-primary/10 font-medium text-primary'
                                        : 'text-muted-foreground hover:bg-primary/5 hover:text-primary',
                                )}
                                onclick={() => (isSidebarOpen = false)}
                            >
                                <Icon class="size-4" />
                                {link.label}
                            </Link>
                        {/each}
                    </div>
                </div>
            {/each}
        </nav>

        <div class="grid gap-4 border-t p-4">
            <div class="flex min-w-0 items-center gap-3 px-1">
                <div class="flex size-9 shrink-0 items-center justify-center rounded-full bg-muted text-xs font-semibold">
                    {userInitials || 'ID'}
                </div>
                <div class="min-w-0">
                    <p class="truncate text-sm font-medium">{userName || 'Interdesa user'}</p>
                    <p class="text-xs text-muted-foreground">Workspace account</p>
                </div>
            </div>
            <Button onclick={() => router.post('/logout')} variant="outline" class="w-full justify-start">Sign out</Button>
        </div>
    </aside>

    <div class="min-h-screen md:pl-64">
        <header class="sticky top-0 z-20 flex h-16 items-center justify-between gap-3 border-b bg-background/95 px-4 backdrop-blur sm:px-6 lg:px-8 print:hidden">
            <div class="flex min-w-0 items-center gap-3">
                <Button
                    variant="ghost"
                    size="icon"
                    class="md:hidden"
                    aria-label={isSidebarOpen ? 'Close navigation' : 'Open navigation'}
                    aria-expanded={isSidebarOpen}
                    onclick={() => (isSidebarOpen = !isSidebarOpen)}
                >
                    {#if isSidebarOpen}<XIcon />{:else}<MenuIcon />{/if}
                </Button>
                <div class="hidden items-center gap-2 text-sm sm:flex">
                    <span class="text-muted-foreground">Workspace</span>
                    <span class="text-muted-foreground/60">/</span>
                    <span class="truncate font-medium">{title}</span>
                </div>
                <span class="truncate text-sm font-medium sm:hidden">{title}</span>
            </div>
            <p class="hidden truncate text-sm text-muted-foreground sm:block">{userName}</p>
        </header>

        <main class="mx-auto grid w-full max-w-screen-2xl gap-6 px-4 py-6 sm:px-6 lg:px-8 lg:py-8">
            <div>
                <p class="text-sm text-muted-foreground">Interdesa billing and customer management</p>
                <h1 class="mt-1 text-2xl font-semibold tracking-tight">{title}</h1>
            </div>
            {@render children()}
        </main>
    </div>
</div>
