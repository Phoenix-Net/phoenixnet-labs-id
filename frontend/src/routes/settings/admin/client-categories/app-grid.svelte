<script lang="ts">
	import ClientAvatar from '#lib/components/client-avatar.svelte';
	import * as InputGroup from '@pocket-id/ui/input-group';
	import { Skeleton } from '@pocket-id/ui/skeleton';
	import { cn } from '@pocket-id/ui/utils';
	import { m } from '#lib/paraglide/messages.js';
	import type { ClientCategory } from '#lib/types/client-category.type.ts';
	import type { Client } from '#lib/types/oidc.type.ts';
	import CheckIcon from '~icons/solar/check-circle-bold';
	import SearchIcon from '~icons/solar/magnifier-linear';

	let {
		searchId,
		clients,
		categories,
		categoryId,
		selected = $bindable()
	}: {
		// The ID of the search field, for the label of the grid
		searchId: string;
		// Every client, or undefined while they load
		clients?: Client[];
		categories: ClientCategory[];
		// The category being edited, whose name the tiles leave out
		categoryId?: string;
		selected: string[];
	} = $props();

	let search = $state('');
	const visible = $derived(
		clients?.filter((client) => client.name.toLowerCase().includes(search.trim().toLowerCase()))
	);

	// Names the category an app would leave when it is added here
	const otherCategory = (client: Client) =>
		client.categoryId === categoryId
			? undefined
			: categories.find((category) => category.id === client.categoryId)?.name;

	function toggle(id: string) {
		selected = selected.includes(id) ? selected.filter((s) => s !== id) : [...selected, id];
	}
</script>

<div class="flex flex-col gap-3">
	<InputGroup.Root>
		<!-- Enter would submit the form around the grid -->
		<InputGroup.Input
			id={searchId}
			type="search"
			autocomplete="off"
			placeholder={m.search_apps()}
			bind:value={search}
			onkeydown={(e: KeyboardEvent) => e.key === 'Enter' && e.preventDefault()}
		/>
		<InputGroup.Addon><SearchIcon /></InputGroup.Addon>
	</InputGroup.Root>
	{#if visible?.length === 0}
		<p class="text-control text-fg-muted wrap-anywhere">
			{search.trim() ? m.no_apps_match_query({ query: search.trim() }) : m.no_apps_in_category()}
		</p>
	{:else}
		<div
			role="group"
			aria-label={m.apps()}
			class="grid grid-cols-3 gap-2 sm:grid-cols-[repeat(auto-fill,minmax(108px,1fr))]"
		>
			{#if visible}
				{#each visible as client (client.id)}
					{const checked = $derived(selected.includes(client.id))}
					{const other = $derived(checked ? undefined : otherCategory(client))}
					<button
						type="button"
						role="checkbox"
						aria-checked={checked}
						title={client.name}
						class={cn(
							'hover:bg-fill-hover focus-visible:outline-ring relative flex min-h-24 min-w-0 flex-col items-center gap-2 rounded-md px-1.5 pt-3 pb-2 text-center inset-ring transition-colors duration-(--dur-fast) focus-visible:outline-2',
							checked
								? 'bg-fill-selected inset-ring-2 inset-ring-(--fg-accent)'
								: 'inset-ring-border'
						)}
						onclick={() => toggle(client.id)}
					>
						{#if checked}
							<CheckIcon class="absolute end-1.5 top-1.5 size-4 text-(--fg-accent)" />
						{/if}
						<ClientAvatar
							id={client.id}
							name={client.name}
							hasLogo={client.hasLogo || client.hasDarkLogo}
							size={40}
						/>
						<span class="flex w-full min-w-0 flex-col">
							<span class="text-caption text-fg truncate font-medium">{client.name}</span>
							{#if other}
								<span class="text-caption text-fg-muted truncate">
									{m.in_category({ name: other })}
								</span>
							{/if}
						</span>
					</button>
				{/each}
			{:else}
				{#each Array(8) as _, i (i)}
					<Skeleton class="h-24 rounded-md" />
				{/each}
			{/if}
		</div>
	{/if}
</div>
