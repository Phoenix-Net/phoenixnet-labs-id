import AuditLogService from '#lib/services/audit-log-service.ts';
import OIDCService from '#lib/services/oidc-service.ts';
import UserGroupService from '#lib/services/user-group-service.ts';
import type { PageLoad } from './$types';
import { countUsersByScope } from './users/user-scopes.ts';

export const load: PageLoad = async () => {
	// Only the totals are shown, so a page of one item is enough
	const one = { pagination: { page: 1, limit: 1 } };

	const [users, groups, clients, activity] = await Promise.all([
		countUsersByScope(),
		new UserGroupService().list(one),
		new OIDCService().listClients(one),
		new AuditLogService().listAllLogs({
			pagination: { page: 1, limit: 8 },
			sort: { column: 'createdAt', direction: 'desc' }
		})
	]);

	return {
		users,
		groupCount: groups.pagination.totalItems,
		clientCount: clients.pagination.totalItems,
		activity: activity.data
	};
};
