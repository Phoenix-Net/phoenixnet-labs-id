import type { Paginated } from '#lib/types/list-request.type.ts';
import type { AccessibleClient, AppCategory } from '#lib/types/oidc.type.ts';

export type AppFolder = AppCategory & { apps: AccessibleClient[] };

// Groups the apps by category, in the order the admin arranged the categories
export function appFolders(apps: AccessibleClient[]): AppFolder[] {
	const folders = new Map<string, AppFolder>();
	for (const app of apps) {
		if (!app.category) continue;
		const folder = folders.get(app.category.id);
		if (folder) folder.apps.push(app);
		else folders.set(app.category.id, { ...app.category, apps: [app] });
	}
	return [...folders.values()].sort(
		(a, b) => a.position - b.position || a.name.localeCompare(b.name)
	);
}

// A folder must show and count all of its apps, so once any app is in one the remaining pages are loaded too
export async function completeFolders(
	list: Paginated<AccessibleClient>,
	loadPage: (page: number) => Promise<Paginated<AccessibleClient>>
) {
	let result = list;
	while (
		result.pagination.currentPage < result.pagination.totalPages &&
		result.data.some((app) => app.category)
	) {
		const next = await loadPage(result.pagination.currentPage + 1);
		result = { ...next, data: [...result.data, ...next.data] };
	}
	return result;
}
