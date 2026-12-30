import test, { expect, type Page } from '@playwright/test';
import authUtil from 'utils/auth.util';
import { oidcClients } from '../data';
import { cleanupBackend } from '../utils/cleanup.util';

test.beforeEach(async () => await cleanupBackend());

const { nextcloud, immich, tailscale } = oidcClients;

async function createCategory(page: Page, name: string, clientIds: string[] = []) {
	const res = await page.request.post('/api/admin/client-categories', {
		data: { name, icon: 'server', clientIds }
	});
	expect(res.ok()).toBeTruthy();
	return (await res.json()).id as string;
}

test('An admin creates a category and users find its apps in a folder', async ({ page }) => {
	await page.goto('/settings/admin/client-categories');
	await page.getByRole('button', { name: 'Add category' }).click();

	const sheet = page.getByRole('dialog');
	await sheet.getByLabel('Name').fill('Engineering');
	await sheet.getByRole('button', { name: /^Icon:/ }).click();
	await page.getByRole('option', { name: 'code square' }).click();
	await sheet.getByRole('searchbox', { name: 'Apps' }).fill('next');
	await expect(sheet.getByRole('checkbox')).toHaveCount(1);
	await sheet.getByRole('checkbox', { name: nextcloud.name }).click();
	await sheet.getByRole('button', { name: 'Add category' }).click();

	await expect(page.getByText('Engineering added')).toBeVisible();
	const row = page.getByRole('list', { name: 'Categories' }).getByRole('listitem');
	await expect(row).toHaveCount(1);
	await expect(row).toContainText(nextcloud.name);

	await page.goto('/settings/apps');
	const moreApps = page.getByRole('list', { name: 'More apps' });
	await expect(moreApps.getByRole('link', { name: immich.name })).toBeVisible();
	await expect(page.getByRole('link', { name: nextcloud.name })).toHaveCount(0);

	await page.getByRole('button', { name: 'Engineering 1 app' }).click();
	await expect(
		page.getByRole('dialog', { name: 'Engineering' }).getByRole('link', { name: nextcloud.name })
	).toHaveAttribute('href', nextcloud.launchURL);
	await page.keyboard.press('Escape');

	// A search finds the apps inside of folders
	await page.getByRole('searchbox', { name: 'Search apps' }).fill(nextcloud.name);
	await expect(page.getByRole('link', { name: nextcloud.name })).toBeVisible();
	await expect(page.getByRole('button', { name: /^Engineering/ })).toHaveCount(0);
});

test('Users choose how My apps shows the categories', async ({ page }) => {
	await createCategory(page, 'Files', [nextcloud.id]);
	await page.goto('/settings/apps');

	const folder = page.getByRole('button', { name: 'Files 1 app' });
	const category = page.getByRole('list', { name: 'Files' });
	const chooseLayout = async (name: string) => {
		await page.getByRole('button', { name: 'Layout' }).click();
		const saved = page.waitForResponse((res) => res.url().endsWith('/users/me/preferences'));
		await page.getByRole('menuitemradio', { name }).click();
		expect((await saved).ok()).toBeTruthy();
	};
	await expect(folder).toBeVisible();

	// Both category layouts show the apps without opening a folder, and the choice is saved with the account instead of the browser
	for (const layout of ['Category rows', 'Category grids']) {
		await chooseLayout(layout);
		await page.evaluate(() => localStorage.clear());
		await page.reload();
		await expect(category.getByRole('link', { name: nextcloud.name })).toBeVisible();
		await expect(folder).toHaveCount(0);
		await expect(
			page.getByRole('list', { name: 'More apps' }).getByRole('link', { name: immich.name })
		).toBeVisible();
	}

	await chooseLayout('All apps, no categories');
	await expect(page.getByRole('list', { name: 'All apps' }).getByRole('listitem')).toHaveCount(2);
	await expect(category).toHaveCount(0);

	await chooseLayout('Folders');
	await expect(folder).toBeVisible();
});

test('Users only see folders with apps they can access', async ({ page }) => {
	await createCategory(page, 'Files', [nextcloud.id]);
	await createCategory(page, 'Photos', [immich.id]);
	await createCategory(page, 'Without launch URL', [tailscale.id]);

	await authUtil.changeUser(page, 'craig');
	await page.goto('/settings/apps');

	await expect(page.getByRole('button', { name: /^Files/ })).toBeVisible();
	await expect(page.getByRole('list', { name: 'Categories' }).getByRole('listitem')).toHaveCount(1);
	expect((await page.request.get('/api/admin/client-categories')).status()).toBe(403);
});

test('Reorder, edit and delete categories', async ({ page }) => {
	await createCategory(page, 'Files', [nextcloud.id]);
	await createCategory(page, 'Photos', [immich.id]);
	await page.goto('/settings/admin/client-categories');
	const rows = page.getByRole('list', { name: 'Categories' }).getByRole('listitem');

	const saved = page.waitForResponse((res) => res.url().endsWith('/client-categories/order'));
	await page.getByRole('button', { name: 'Reorder Photos' }).press('ArrowUp');
	expect((await saved).ok()).toBeTruthy();
	await page.reload();
	await expect(rows.first()).toContainText('Photos');

	await page.getByRole('button', { name: 'Photos', exact: true }).click();
	const sheet = page.getByRole('dialog');
	await sheet.getByLabel('Name').fill('Pictures');
	await sheet.getByRole('button', { name: 'Save' }).click();
	await expect(rows.first()).toContainText('Pictures');
	await expect(rows.first()).toContainText(immich.name);

	await page.getByRole('button', { name: 'Actions for Pictures' }).click();
	await page.getByRole('menuitem', { name: 'Delete' }).click();
	await page.getByRole('alertdialog').getByRole('button', { name: 'Delete category' }).click();
	await expect(rows).toHaveCount(1);

	// Its app stays and shows outside of the folders again
	await page.goto('/settings/apps');
	await expect(
		page.getByRole('list', { name: 'More apps' }).getByRole('link', { name: immich.name })
	).toBeVisible();
});

test('Set the category on a client and filter the clients by it', async ({ page }) => {
	const id = await createCategory(page, 'Files');
	await page.goto(`/settings/admin/clients/${nextcloud.id}`);
	await page.getByRole('combobox', { name: 'Category' }).click();
	await page.getByRole('option', { name: 'Files' }).click();
	await page.getByRole('button', { name: 'Save' }).click();
	await expect
		.poll(
			async () =>
				(await (await page.request.get(`/api/admin/clients/${nextcloud.id}`)).json()).categoryId
		)
		.toBe(id);

	await page.goto('/settings/admin/clients');
	await expect(page.getByRole('row').filter({ hasText: nextcloud.name })).toContainText('Files');
	const filtered = await page.request.get(`/api/admin/clients?filters[categoryId][0]=${id}`);
	expect((await filtered.json()).data.map((c: { id: string }) => c.id)).toEqual([nextcloud.id]);
});
