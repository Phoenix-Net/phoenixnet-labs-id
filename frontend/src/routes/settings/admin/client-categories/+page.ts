import ClientCategoryService from '#lib/services/client-category-service.ts';
import type { PageLoad } from './$types';

export const load: PageLoad = async () => ({
	categories: await new ClientCategoryService().list()
});
