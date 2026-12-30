<script lang="ts">
	import ClientAvatar from '#lib/components/client-avatar.svelte';
	import ScopeIcon from '#lib/components/scope-icon.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import type { AppFolder } from './app-folders.ts';

	let { folder, onOpen }: { folder: AppFolder; onOpen: () => void } = $props();

	// The preview has room for six logos, and with more apps the last place counts the rest
	const maxLogos = 6;
	const previewed = $derived(
		folder.apps.length > maxLogos ? folder.apps.slice(0, maxLogos - 1) : folder.apps
	);
	const hidden = $derived(folder.apps.length - previewed.length);
</script>

<button
	type="button"
	aria-haspopup="dialog"
	class="bg-surface hover:shadow-popover focus-visible:outline-ring flex w-full min-w-0 flex-col gap-4 rounded-lg p-4 text-start shadow-[inset_0_0_0_1px_var(--border),0_1px_2px_rgb(0_0_0/0.06)] transition-[box-shadow,translate,scale] duration-(--dur-base) hover:-translate-y-0.5 focus-visible:outline-2 active:scale-(--press-scale)"
	onclick={onOpen}
>
	<span
		aria-hidden="true"
		class="bg-fill-muted grid h-22 w-full grid-cols-3 place-content-center place-items-center gap-2 rounded-md px-2"
	>
		{#each previewed as app (app.id)}
			<ClientAvatar
				id={app.id}
				name={app.name}
				hasLogo={app.hasLogo || app.hasDarkLogo}
				size={32}
			/>
		{/each}
		{#if hidden > 0}
			<span class="text-caption text-fg-muted font-medium tabular-nums">+{hidden}</span>
		{/if}
	</span>
	<span class="flex w-full min-w-0 items-center gap-2.5">
		<ScopeIcon name={folder.icon || 'folder'} class="size-5 shrink-0 text-(--fg-accent)" />
		<span class="flex min-w-0 flex-col">
			<span class="text-control text-fg truncate font-medium">{folder.name}</span>
			<span class="text-caption text-fg-muted">{m.apps_count({ count: folder.apps.length })}</span>
		</span>
	</span>
</button>
