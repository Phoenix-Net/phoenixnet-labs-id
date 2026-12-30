import { m } from '#lib/paraglide/messages.js';
import type { ClientCategory } from '#lib/types/client-category.type.ts';

export const defaultCategoryIcon = 'folder';

// What companies usually sort their apps by: teams, work, money, media and infrastructure
export const suggestedCategoryIcons = [
	defaultCategoryIcon,
	'case-round',
	'buildings',
	'users-group-rounded',
	'user-id',
	'headphones-round',
	'chat-round-dots',
	'letter',
	'calendar',
	'document-text',
	'notebook',
	'book',
	'square-academic-cap',
	'checklist-minimalistic',
	'chart-2',
	'wallet',
	'bill-list',
	'tag-price',
	'cart-large-2',
	'shop',
	'box',
	'delivery',
	'sledgehammer',
	'settings',
	'code-square',
	'bug',
	'server',
	'database',
	'cloud',
	'monitor',
	'smartphone',
	'printer',
	'shield-keyhole',
	'palette',
	'gallery',
	'videocamera-record',
	'music-note-2',
	'global',
	'map-point',
	'home-smile',
	'star',
	'rocket'
];

// The options of the select that puts a client into a category
export const categoryItems = (categories: ClientCategory[]) => [
	{ value: '', label: m.no_category() },
	...categories.map(({ id, name }) => ({ value: id, label: name }))
];
