import type { ClientMetaData } from './oidc.type';

export type ClientCategory = {
	id: string;
	createdAt: string;
	name: string;
	// The Solar icon name
	icon: string;
	clients: ClientMetaData[];
};

export type ClientCategoryInput = {
	name: string;
	icon: string;
	clientIds: string[];
};
