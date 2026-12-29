import { m } from '#lib/paraglide/messages.js';
import type { Features } from '#lib/types/feature.type.ts';
import Home from '~icons/solar/home-2-bold-duotone';
import Directory from '~icons/solar/users-group-two-rounded-bold-duotone';
import type { Component } from 'svelte';
import type { NavGroup } from './nav-items.ts';

export const OVERVIEW_URL = '/settings/admin';
export const CONFIG_URL = '/settings/admin/application-configuration';

type Leaf = { href: string; label: string };
// A section with children folds, one without is a link itself
export type ConsoleSection = { id: string; label: string; icon: Component } & (
	| { href: string; children?: undefined }
	| { href?: undefined; children: Leaf[] }
);

// The admin pages have their own menu, which every page of the user's own account leaves
export const isAdminPath = (pathname: string) =>
	pathname === OVERVIEW_URL ||
	pathname.startsWith(OVERVIEW_URL + '/') ||
	pathname === '/settings/audit-log/global';

// The phone drawer lists every destination in the groups the other layouts use, so there the overview joins the admin group
export const withOverview = (groups: NavGroup[]): NavGroup[] =>
	groups.map((group, i) =>
		i === 1
			? {
					...group,
					items: [{ href: OVERVIEW_URL, label: m.overview(), icon: Home }, ...group.items]
				}
			: group
	);

// Sorts the admin destinations into sections that fold, leaving out what a disabled feature hides
export function consoleSections(group: NavGroup, features: Features | null): ConsoleSection[] {
	const item = (path: string) => group.items.find((i) => i.href === path);
	const users = item('/settings/admin/users')!;
	const userGroups = item('/settings/admin/user-groups')!;
	const clients = item('/settings/admin/clients')!;
	const auditLog = item('/settings/audit-log/global')!;
	const configuration = item(CONFIG_URL)!;
	const applications = [
		clients,
		item('/settings/admin/claim-mappings'),
		item('/settings/admin/apis')
	].filter((i) => !!i);
	const category = (id: string, label: string) => ({ href: `${CONFIG_URL}/${id}`, label });

	return [
		{ id: 'overview', label: m.overview(), icon: Home, href: OVERVIEW_URL },
		{ id: 'directory', label: m.directory(), icon: Directory, children: [users, userGroups] },
		// A section with a single page would only add a click
		applications.length > 1
			? { id: 'applications', label: m.applications(), icon: clients.icon, children: applications }
			: { id: 'applications', ...clients },
		{ id: 'audit-log', ...auditLog },
		{
			id: 'configuration',
			label: configuration.label,
			icon: configuration.icon,
			children: [
				category('general', m.general()),
				category('features', m.config_tab_features()),
				category('signup', m.config_tab_signup()),
				category('signin', m.config_tab_signin()),
				category('email', m.email()),
				...(features?.ldap.enabled ? [category('ldap', m.ldap())] : []),
				category('oidc', m.oidc()),
				category('appearance', m.appearance())
			]
		}
	];
}
