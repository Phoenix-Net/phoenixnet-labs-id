<script lang="ts">
	import { openConfirmDialog } from '#lib/components/confirm-dialog/index.ts';
	import EmptyList from '#lib/components/empty-list.svelte';
	import PageHeader from '#lib/components/page-header.svelte';
	import ScopeIcon from '#lib/components/scope-icon.svelte';
	import { Button, buttonVariants } from '@pocket-id/ui/button';
	import * as DropdownMenu from '@pocket-id/ui/dropdown-menu';
	import { cn } from '@pocket-id/ui/utils';
	import { m } from '#lib/paraglide/messages.js';
	import ClientCategoryService from '#lib/services/client-category-service.ts';
	import type { ClientCategory } from '#lib/types/client-category.type.ts';
	import { openOnCreateParam } from '#lib/utils/create-param-util.ts';
	import { axiosErrorToast } from '#lib/utils/error-util.ts';
	import { cssMs } from '#lib/utils/style.ts';
	import PlusIcon from '~icons/solar/add-circle-bold';
	import EllipsisIcon from '~icons/solar/menu-dots-bold';
	import PencilIcon from '~icons/solar/pen-bold';
	import ReorderIcon from '~icons/solar/reorder-linear';
	import Trash2Icon from '~icons/solar/trash-bin-minimalistic-bold';
	import { tick } from 'svelte';
	import { toast } from 'svelte-sonner';
	import CategorySheet from './category-sheet.svelte';
	import { defaultCategoryIcon } from './category-util';

	let { data } = $props();

	const categoryService = new ClientCategoryService();

	let categories = $state(data.categories);
	let sheetOpen = $state(false);
	let edited = $state<ClientCategory>();
	openOnCreateParam(() => openSheet());

	function openSheet(category?: ClientCategory) {
		edited = category;
		sheetOpen = true;
	}

	async function refresh() {
		categories = await categoryService.list();
	}

	function confirmDelete(category: ClientCategory) {
		openConfirmDialog({
			title: m.delete_name_question({ name: category.name }),
			message: m.delete_category_consequence(),
			confirm: {
				label: m.delete_category(),
				destructive: true,
				action: async () => {
					try {
						await categoryService.remove(category.id);
						toast.success(m.name_deleted({ name: category.name }));
						await refresh();
					} catch (e) {
						axiosErrorToast(e);
					}
				}
			}
		});
	}

	let drag = $state<{
		from: number;
		startY: number;
		rowHeight: number;
		offset: number;
		dropping: boolean;
	} | null>(null);
	const dragTarget = $derived(drag ? drag.from + Math.round(drag.offset / drag.rowHeight) : -1);

	// The order changes right away, and goes back to the previous one when saving fails
	function move(from: number, to: number) {
		const previous = categories;
		const reordered = [...categories];
		reordered.splice(to, 0, ...reordered.splice(from, 1));
		categories = reordered;
		categoryService.reorder(reordered.map((category) => category.id)).catch((e) => {
			categories = previous;
			axiosErrorToast(e);
		});
	}

	// The dragged row follows the pointer while the rows it passes slide over to make room
	function rowOffset(index: number) {
		if (!drag) return 0;
		if (index === drag.from) return drag.offset;
		if (index > drag.from && index <= dragTarget) return -drag.rowHeight;
		if (index < drag.from && index >= dragTarget) return drag.rowHeight;
		return 0;
	}

	function startDrag(e: PointerEvent, from: number) {
		if (e.button !== 0 || drag) return;
		const grip = e.currentTarget as HTMLElement;
		grip.setPointerCapture(e.pointerId);
		const rowHeight = grip.closest('li')!.offsetHeight;
		drag = { from, startY: e.clientY, rowHeight, offset: 0, dropping: false };
	}

	function moveDrag(e: PointerEvent) {
		if (!drag || drag.dropping) return;
		const min = -drag.from * drag.rowHeight;
		const max = (categories.length - 1 - drag.from) * drag.rowHeight;
		drag.offset = Math.min(Math.max(e.clientY - drag.startY, min), max);
	}

	// The row glides into its slot before the order changes, so the list never jumps
	async function endDrag() {
		if (!drag || drag.dropping) return;
		const { from } = drag;
		const target = dragTarget;
		drag.offset = (target - from) * drag.rowHeight;
		drag.dropping = true;
		await new Promise((resolve) => setTimeout(resolve, cssMs('--dur-base')));
		if (target !== from) move(from, target);
		drag = null;
	}

	async function moveWithKeyboard(e: KeyboardEvent, index: number) {
		const step = e.key === 'ArrowUp' ? -1 : e.key === 'ArrowDown' ? 1 : 0;
		if (!step || !categories[index + step] || drag) return;
		e.preventDefault();
		const grip = e.currentTarget as HTMLElement;
		move(index, index + step);
		// Svelte moves the row's node to reorder the list, which drops its focus
		await tick();
		grip.focus();
	}
</script>

<svelte:head>
	<title>{m.categories()}</title>
</svelte:head>

{#snippet addButton()}
	<Button onclick={() => openSheet()}>
		<PlusIcon />
		{m.add_category()}
	</Button>
{/snippet}

<div class="flex flex-col">
	<PageHeader
		title={m.categories()}
		description={categories.length > 0 ? m.categories_page_description() : undefined}
	>
		{#snippet actions()}
			{#if categories.length > 0}
				{@render addButton()}
			{/if}
		{/snippet}
	</PageHeader>

	{#if categories.length === 0}
		<EmptyList columns={[m.name(), m.apps()]} title={m.add_your_first_category()}>
			{#snippet description()}
				{m.categories_page_description()}
			{/snippet}
			{#snippet action()}
				{@render addButton()}
			{/snippet}
		</EmptyList>
	{:else}
		<ul
			aria-label={m.categories()}
			class={cn(
				'in-data-console:bg-surface mt-10 border-y select-none in-data-console:mt-6 in-data-console:overflow-hidden in-data-console:rounded-lg in-data-console:border',
				drag && 'cursor-grabbing'
			)}
		>
			{#each categories as category, i (category.id)}
				{const dragged = $derived(drag?.from === i)}
				<li
					class={cn(
						'bg-surface hover:bg-fill-row-hover relative flex min-h-(--row-2line) items-center gap-3 border-b px-2 py-2 last:border-b-0',
						drag &&
							(!dragged || drag.dropping) &&
							'transition-transform duration-(--dur-base) ease-(--ease-out)',
						dragged && 'bg-surface-raised shadow-popover z-1'
					)}
					style:transform={drag ? `translateY(${rowOffset(i)}px)` : undefined}
				>
					<!-- The grip and the menu sit above the name button, which stretches over the whole row -->
					<button
						type="button"
						aria-label={m.reorder_name({ name: category.name })}
						aria-keyshortcuts="ArrowUp ArrowDown"
						class={cn(
							'text-fg-subtle hover:text-fg focus-visible:outline-ring relative z-1 flex size-8 shrink-0 touch-none items-center justify-center rounded-xs transition-colors duration-(--dur-fast) focus-visible:outline-2',
							drag ? 'cursor-grabbing' : 'cursor-grab',
							dragged && 'text-fg'
						)}
						onpointerdown={(e) => startDrag(e, i)}
						onpointermove={moveDrag}
						onpointerup={endDrag}
						onpointercancel={endDrag}
						onkeydown={(e) => moveWithKeyboard(e, i)}
					>
						<ReorderIcon class="size-4" />
					</button>
					<span
						class="bg-fill-muted rounded-tile-8 inset-ring-border grid size-8 shrink-0 place-items-center inset-ring"
					>
						<ScopeIcon
							name={category.icon || defaultCategoryIcon}
							class="size-4.5 text-(--fg-accent)"
						/>
					</span>
					<div class="flex min-w-0 flex-1 flex-col">
						<button
							type="button"
							class="text-control text-fg focus-visible:after:outline-ring truncate text-start font-medium outline-none after:absolute after:inset-0 focus-visible:after:outline-2 focus-visible:after:-outline-offset-2"
							onclick={() => openSheet(category)}
						>
							{category.name}
						</button>
						<span class="text-caption text-fg-muted truncate">
							{category.clients.length === 0
								? m.no_apps_in_category()
								: category.clients.map((client) => client.name).join(', ')}
						</span>
					</div>
					<span class="text-control text-fg-muted shrink-0 tabular-nums max-sm:hidden">
						{m.apps_count({ count: category.clients.length })}
					</span>
					<DropdownMenu.Root>
						<DropdownMenu.Trigger
							class={cn(
								buttonVariants({ variant: 'ghost', size: 'icon-sm' }),
								'relative z-1 shrink-0'
							)}
							aria-label={m.actions_for_name({ name: category.name })}
						>
							<EllipsisIcon />
						</DropdownMenu.Trigger>
						<DropdownMenu.Content align="end">
							<DropdownMenu.Item onclick={() => openSheet(category)}>
								<PencilIcon />
								{m.edit_ellipsis()}
							</DropdownMenu.Item>
							<DropdownMenu.Item variant="destructive" onclick={() => confirmDelete(category)}>
								<Trash2Icon />
								{m.delete_ellipsis()}
							</DropdownMenu.Item>
						</DropdownMenu.Content>
					</DropdownMenu.Root>
				</li>
			{/each}
		</ul>
	{/if}
</div>

<CategorySheet bind:open={sheetOpen} category={edited} {categories} onSaved={refresh} />
