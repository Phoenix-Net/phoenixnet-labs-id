<script lang="ts">
	import { page } from '$app/state';
	import Logo from '#lib/components/logo.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import appConfigStore from '#lib/stores/application-configuration-store.ts';
	import { commandPalette } from '#lib/stores/command-palette-store.svelte.ts';
	import type { Features } from '#lib/types/feature.type.ts';
	import { fitText } from '#lib/utils/fit-text-util.ts';
	import { modKey } from '#lib/utils/keyboard-util.ts';
	import { cssMs } from '#lib/utils/style.ts';
	import * as Tooltip from '@pocket-id/ui/tooltip';
	import { cn } from '@pocket-id/ui/utils';
	import { PersistedState } from 'runed';
	import type { Component } from 'svelte';
	import { slide } from 'svelte/transition';
	import ChevronDown from '~icons/solar/alt-arrow-down-linear';
	import Search from '~icons/solar/magnifier-linear';
	import HelpIcon from '~icons/solar/question-circle-linear';
	import CircleChevronUp from '~icons/solar/round-alt-arrow-up-linear';
	import ShieldIcon from '~icons/solar/shield-user-bold-duotone';
	import AppsIcon from '~icons/solar/widget-linear';
	import AccountMenu from '../account-menu.svelte';
	import {
		CONFIG_URL,
		consoleSections,
		isAdminPath,
		OVERVIEW_URL,
		withOverview,
		type ConsoleSection
	} from '../console-nav.ts';
	import { activeHref } from '../nav-items.ts';
	import PhoneNav from '../phone-nav.svelte';
	import type { ShellProps } from './registry.ts';

	let { groups, versionInformation, showUpdate, children }: ShellProps = $props();

	const pathname = $derived(page.url.pathname);
	const versionLabel = $derived(`Pocket ID ${versionInformation.currentVersion}`);

	// Users and admins see two different menus, and an admin switches between them with the links in the sidebar's foot and the bar
	const adminGroup = $derived(groups[1]);
	const admin = $derived(!!adminGroup && isAdminPath(pathname));
	const sections = $derived(
		adminGroup ? consoleSections(adminGroup, page.data.features as Features | null) : []
	);
	const current = $derived(activeHref(groups, pathname));

	// Detail pages keep the list they belong to marked, while the overview would otherwise match every admin page
	// Moving to a new domain is a page of its own that opens from the general settings, so it marks those
	const isActive = (href: string) =>
		pathname === href ||
		(href !== OVERVIEW_URL && pathname.startsWith(href + '/')) ||
		(href === `${CONFIG_URL}/general` && pathname === `${CONFIG_URL}/domain-move`);

	// Pages made of cards lie on the background color, the others are one surface
	const onBackground = $derived(
		page.route.id === '/settings/apps' || page.route.id === '/settings/admin'
	);

	// A section starts open while it holds the current page, until someone folds or unfolds it
	const openSections = new PersistedState<Record<string, boolean>>('console-nav-open', {});
	const holdsCurrent = (section: ConsoleSection) =>
		!!section.children?.some(({ href }) => isActive(href));
	const isOpen = (section: ConsoleSection) =>
		openSections.current[section.id] ?? holdsCurrent(section);

	const ROW =
		'group focus-visible:outline-ring flex min-h-9 w-full items-center gap-3 rounded-sm px-3 py-1.5 text-start text-sm outline-offset-[-2px] transition-colors duration-(--dur-fast) focus-visible:outline-2';
	const rowColor = (active: boolean) =>
		active
			? 'bg-[color-mix(in_oklab,var(--primary-control)_10%,transparent)] text-(--fg-accent) font-semibold'
			: 'text-fg hover:bg-fill-hover font-medium';
	const BAR_BUTTON =
		'text-fg-muted hover:bg-fill-hover hover:text-fg focus-visible:outline-ring grid size-9 shrink-0 place-items-center rounded-sm outline-offset-[-2px] transition-colors duration-(--dur-fast) focus-visible:outline-2';
</script>

{#snippet navLink(href: string, label: string, Icon: Component | undefined, active: boolean)}
	<a {href} aria-current={active ? 'page' : undefined} class={cn(ROW, rowColor(active))}>
		{#if Icon}
			<Icon
				class={cn(
					'size-[17px] shrink-0',
					active ? 'text-primary-control' : 'text-fg-muted group-hover:text-fg'
				)}
			/>
		{/if}
		<!-- Children line up with the label of their section, past its icon -->
		<span class={cn('min-w-0 truncate', !Icon && 'ps-[29px]')}>{label}</span>
	</a>
{/snippet}

<!-- The data attribute lets shared parts, such as tables and page headers, follow this layout with in-data-console: utilities -->
<div data-console class={cn('bg-surface flex min-h-dvh', admin && 'with-bar')}>
	<aside
		data-slot="app-sidebar"
		class="bg-sidebar sticky top-0 hidden h-dvh w-(--sidebar-w) shrink-0 flex-col shadow-[inset_-1px_0_0_var(--border)] lg:flex rtl:shadow-[inset_1px_0_0_var(--border)]"
	>
		<div
			class="flex h-16 shrink-0 items-center gap-2 ps-6 pe-3 shadow-[inset_0_-1px_0_var(--border)]"
		>
			<a
				href="/"
				class="focus-visible:outline-ring flex min-w-0 flex-1 items-center gap-2.5 rounded-sm focus-visible:outline-2 focus-visible:outline-offset-2"
				aria-label={$appConfigStore.appName}
			>
				<Logo class="size-7 shrink-0" />
				<span class="text-title truncate" {@attach fitText($appConfigStore.appName)}>
					{$appConfigStore.appName}
				</span>
			</a>
			<!-- The admin pages have a search field in their bar instead -->
			{#if !admin}
				<Tooltip.Root>
					<Tooltip.Trigger>
						{#snippet child({ props })}
							<button
								{...props}
								type="button"
								aria-label={m.search_or_jump_to()}
								aria-haspopup="dialog"
								onclick={() => (commandPalette.open = true)}
								class={BAR_BUTTON}
							>
								<Search class="size-4" />
							</button>
						{/snippet}
					</Tooltip.Trigger>
					<Tooltip.Content side="bottom">
						{m.search_or_jump_to()}<span class="text-inverse-muted">{modKey}K</span>
					</Tooltip.Content>
				</Tooltip.Root>
			{/if}
		</div>

		<nav
			aria-label={m.main()}
			class="scroll-fade-y flex min-h-0 flex-1 flex-col gap-0.5 overflow-y-auto px-3 py-4"
		>
			{#if admin}
				<h2 class="text-heading px-3 pb-2">{adminGroup.label}</h2>
				{#each sections as section (section.id)}
					{#if section.children}
						{const open = $derived(isOpen(section))}
						<button
							type="button"
							aria-expanded={open}
							onclick={() => (openSections.current[section.id] = !open)}
							class={cn(ROW, rowColor(false), !open && holdsCurrent(section) && 'font-semibold')}
						>
							<section.icon class="text-fg-muted group-hover:text-fg size-[17px] shrink-0" />
							<span class="min-w-0 flex-1 truncate">{section.label}</span>
							<ChevronDown
								class={cn(
									'text-fg-muted size-4 shrink-0 transition-transform duration-(--dur-fast)',
									open && 'rotate-180'
								)}
							/>
						</button>
						{#if open}
							<ul
								class="flex flex-col gap-0.5"
								transition:slide={{ duration: cssMs('--dur-fast') }}
							>
								{#each section.children as child (child.href)}
									<li>
										{@render navLink(child.href, child.label, undefined, isActive(child.href))}
									</li>
								{/each}
							</ul>
						{/if}
					{:else}
						{@render navLink(section.href, section.label, section.icon, isActive(section.href))}
					{/if}
				{/each}
			{:else}
				{#each groups[0].items as item (item.href)}
					{@render navLink(item.href, item.label, item.icon, item.href === current)}
				{/each}
			{/if}
		</nav>

		<div class="flex shrink-0 flex-col gap-0.5 px-3 py-3 shadow-[inset_0_1px_0_var(--border)]">
			{#if !admin}
				<AccountMenu variant="row" version={versionLabel} />
				{#if adminGroup}
					{@render navLink(OVERVIEW_URL, m.admin(), ShieldIcon, false)}
				{/if}
			{/if}
			{#if showUpdate}
				<a
					href="https://github.com/pocket-id/pocket-id/releases/latest"
					target="_blank"
					rel="noopener noreferrer"
					title="Pocket ID {versionInformation.newestVersion}"
					class={cn(ROW, rowColor(false))}
				>
					<CircleChevronUp class="size-[17px] shrink-0" />
					<span class="min-w-0 truncate">{m.update_available()}</span>
				</a>
			{/if}
			<p class="text-fg-muted truncate px-3 pt-1 text-xs leading-5 tabular-nums">{versionLabel}</p>
		</div>
	</aside>

	<div class={cn('flex min-w-0 flex-1 flex-col', onBackground && 'on-background bg-(--shell-bg)')}>
		<PhoneNav
			groups={withOverview(groups)}
			version={versionLabel}
			newestVersion={showUpdate ? versionInformation.newestVersion : null}
			class="sm:flex lg:hidden"
		/>
		{#if admin}
			<header
				data-slot="app-top-bar"
				class="bg-sidebar sticky top-0 z-(--z-nav) hidden h-16 shrink-0 items-center gap-2 px-8 shadow-[inset_0_-1px_0_var(--border)] [view-transition-name:top-bar-tabs] lg:flex xl:px-10"
			>
				<button
					type="button"
					aria-haspopup="dialog"
					onclick={() => (commandPalette.open = true)}
					class="bg-surface text-fg-muted hover:text-fg focus-visible:outline-ring flex h-10 w-full max-w-md min-w-0 items-center gap-2.5 rounded-sm px-3 text-sm shadow-[inset_0_0_0_1px_var(--border)] transition-colors duration-(--dur-fast) focus-visible:outline-2 focus-visible:outline-offset-2"
				>
					<Search class="size-4 shrink-0" />
					<span class="min-w-0 flex-1 truncate text-start">{m.search_or_jump_to()}</span>
					<span class="keycap" aria-hidden="true">{modKey}K</span>
				</button>
				<span class="flex-1"></span>
				<Tooltip.Root>
					<Tooltip.Trigger>
						{#snippet child({ props })}
							<a
								{...props}
								href="https://pocket-id.org/docs"
								target="_blank"
								rel="noopener noreferrer"
								aria-label={m.docs()}
								class={BAR_BUTTON}
							>
								<HelpIcon class="size-5" />
							</a>
						{/snippet}
					</Tooltip.Trigger>
					<Tooltip.Content side="bottom">{m.docs()}</Tooltip.Content>
				</Tooltip.Root>
				<Tooltip.Root>
					<Tooltip.Trigger>
						{#snippet child({ props })}
							<a {...props} href="/settings/apps" aria-label={m.my_apps()} class={BAR_BUTTON}>
								<AppsIcon class="size-5" />
							</a>
						{/snippet}
					</Tooltip.Trigger>
					<Tooltip.Content side="bottom">{m.my_apps()}</Tooltip.Content>
				</Tooltip.Root>
				<span aria-hidden="true" class="bg-border mx-1 h-6 w-px shrink-0"></span>
				<AccountMenu variant="bar" />
			</header>
		{/if}
		{@render children()}
	</div>
</div>

<style>
	/* The strip kept free for the scrollbar and the overscroll bounce show the body, which continues the page's color */
	:global(body:has(.on-background)) {
		background: var(--shell-bg);
	}

	/* Anchors and a page's own sticky panels stop below the bar instead of sliding under it */
	@media (width >= 64rem) {
		:global(html:has(.with-bar)) {
			--clear-top: calc(var(--spacing) * 16);
			scroll-padding-top: var(--clear-top);
		}
	}
</style>
