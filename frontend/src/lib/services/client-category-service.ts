import type { ClientCategory, ClientCategoryInput } from '#lib/types/client-category.type.ts';
import { pathSegment } from '#lib/utils/path-segment-util.ts';
import APIService from './api-service';

class ClientCategoryService extends APIService {
	// Every category in the order users see them
	list = async () => (await this.api.get('/admin/client-categories')).data as ClientCategory[];

	create = async (category: ClientCategoryInput) =>
		(await this.api.post('/admin/client-categories', category)).data as ClientCategory;

	update = async (id: string, category: ClientCategoryInput) =>
		(await this.api.put(`/admin/client-categories/${pathSegment(id)}`, category))
			.data as ClientCategory;

	reorder = async (ids: string[]) => {
		await this.api.put('/admin/client-categories/order', { ids });
	};

	remove = async (id: string) => {
		await this.api.delete(`/admin/client-categories/${pathSegment(id)}`);
	};
}

export default ClientCategoryService;
