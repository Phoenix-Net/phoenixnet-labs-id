<script lang="ts">
	import FormInput from '#lib/components/form/form-input.svelte';
	import MultiSelect from '#lib/components/form/multi-select.svelte';
	import ScopeIconPicker from '#lib/components/form/scope-icon-picker.svelte';
	import { Button } from '@pocket-id/ui/button';
	import * as Sheet from '@pocket-id/ui/sheet';
	import { m } from '#lib/paraglide/messages.js';
	import ClientCategoryService from '#lib/services/client-category-service.ts';
	import OIDCService from '#lib/services/oidc-service.ts';
	import type { ClientCategory } from '#lib/types/client-category.type.ts';
	import type { ClientMetaData } from '#lib/types/oidc.type.ts';
	import { axiosErrorToast } from '#lib/utils/error-util.ts';
	import { preventDefault } from '#lib/utils/event-util.ts';
	import { createForm } from '#lib/utils/form-util.ts';
	import { untrack } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { z } from 'zod/v4';
	import { defaultCategoryIcon, suggestedCategoryIcons } from './category-util';

	let {
		open = $bindable(),
		category,
		onSaved
	}: {
		open: boolean;
		// The category to edit, or undefined to create a new one
		category?: ClientCategory;
		onSaved: () => unknown;
	} = $props();

	const categoryService = new ClientCategoryService();
	const oidcService = new OIDCService();
	const formId = $props.id();

	let isLoading = $state(false);
	let clients = $state<ClientMetaData[]>([]);

	const formStore = createForm(
		z.object({
			name: z.string().trim().min(1).max(50),
			icon: z.string(),
			clientIds: z.array(z.string())
		}),
		{ name: '', icon: defaultCategoryIcon, clientIds: [] as string[] }
	);
	const { inputs } = formStore;

	$effect(() => {
		if (!open) return;
		untrack(() => {
			// The clients of the category are known already, so they show while the others load
			clients = category?.clients ?? [];
			formStore.commit({
				name: category?.name ?? '',
				icon: category?.icon || defaultCategoryIcon,
				clientIds: clients.map((client) => client.id)
			});
			formStore.reset();
			loadClients().catch(axiosErrorToast);
		});
	});

	// The server caps a page at 100 clients, so every page is loaded for the select to search all of them
	async function loadClients() {
		const loaded: ClientMetaData[] = [];
		let totalPages = 1;
		for (let page = 1; page <= totalPages; page++) {
			const result = await oidcService.listClients({
				pagination: { page, limit: 100 },
				sort: { column: 'name', direction: 'asc' }
			});
			loaded.push(...result.data);
			totalPages = result.pagination.totalPages;
		}
		clients = loaded;
	}

	async function onSubmit() {
		const data = formStore.validate();
		if (!data) return;
		isLoading = true;
		try {
			const saved = category
				? await categoryService.update(category.id, data)
				: await categoryService.create(data);
			open = false;
			toast.success(category ? m.changes_saved() : m.name_added({ name: saved.name }));
			await onSaved();
		} catch (e) {
			axiosErrorToast(e);
		} finally {
			isLoading = false;
		}
	}
</script>

<Sheet.Root bind:open>
	<Sheet.Content title={category ? category.name : m.add_category()}>
		<form id={formId} onsubmit={preventDefault(onSubmit)} class="flex flex-col gap-6">
			<FormInput
				label={m.name()}
				placeholder={m.category_name_placeholder()}
				autocomplete="off"
				bind:input={$inputs.name}
			/>
			<FormInput
				label={m.icon()}
				description={m.category_icon_helper()}
				labelFor="{formId}-icon"
				input={$inputs.icon}
			>
				<ScopeIconPicker
					id="{formId}-icon"
					suggested={suggestedCategoryIcons}
					bind:value={$inputs.icon.value}
				/>
			</FormInput>
			<FormInput
				label={m.apps()}
				optional
				description={m.category_apps_helper()}
				labelFor="{formId}-apps"
				input={$inputs.clientIds}
			>
				<MultiSelect
					id="{formId}-apps"
					items={clients.map(({ id, name }) => ({ value: id, label: name }))}
					bind:selectedItems={$inputs.clientIds.value}
				/>
			</FormInput>
		</form>
		{#snippet footer()}
			<Button variant="ghost" onclick={() => (open = false)}>{m.cancel()}</Button>
			<Button type="submit" form={formId} {isLoading}>
				{category ? m.save() : m.add_category()}
			</Button>
		{/snippet}
	</Sheet.Content>
</Sheet.Root>
