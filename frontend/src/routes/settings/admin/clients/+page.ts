import ClientCategoryService from '#lib/services/client-category-service.ts';
import OIDCService from '#lib/services/oidc-service.ts';
import type { PageLoad } from './$types';

export const load: PageLoad = async () => {
	const [clients, categories] = await Promise.all([
		new OIDCService().listClients({ pagination: { page: 1, limit: 1 } }),
		new ClientCategoryService().list()
	]);
	return { empty: clients.pagination.totalItems === 0, categories };
};
