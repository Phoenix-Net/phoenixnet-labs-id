<script lang="ts">
	import PageHeader from '#lib/components/page-header.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import appConfigStore from '#lib/stores/application-configuration-store.ts';
	import { translateAuditLogEvent } from '#lib/utils/audit-log-translator.ts';
	import { formatRelativeTime } from '#lib/utils/locale.util.ts';
	import { Badge } from '@pocket-id/ui/badge';
	import type { Snippet } from 'svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	const RELEASES_URL = 'https://github.com/pocket-id/pocket-id/releases/latest';

	const version = $derived(data.versionInformation);
	const updateAvailable = $derived(version.isUpToDate === false);

	const totals = $derived([
		{ label: m.users(), count: data.users.all, href: '/settings/admin/users' },
		{ label: m.groups(), count: data.groupCount, href: '/settings/admin/user-groups' },
		{ label: m.clients(), count: data.clientCount, href: '/settings/admin/clients' }
	]);

	type Task = { type: string; text: string; href: string; external?: boolean };
	const tasks = $derived.by(() => {
		const list: Task[] = [];
		const todo = (text: string, href: string) =>
			list.push({ type: m.task_type_todo(), text, href });
		if (updateAvailable) {
			list.push({
				type: m.task_type_update(),
				text: `Pocket ID ${version.newestVersion}`,
				href: RELEASES_URL,
				external: true
			});
		}
		if (data.clientCount === 0) {
			todo(m.connect_your_first_app(), '/settings/admin/clients?new');
		}
		if (data.users.admins === 1) {
			todo(m.task_single_admin(), '/settings/admin/users');
		}
		if ($appConfigStore.emailVerification !== 'disabled' && data.users.unverified > 0) {
			todo(m.task_unverified_users({ count: data.users.unverified }), '/settings/admin/users');
		}
		if (!$appConfigStore.smtpEnabled) {
			todo(
				m.task_no_email({ appName: $appConfigStore.appName }),
				'/settings/admin/application-configuration/email'
			);
		}
		return list;
	});

	const link =
		'text-control text-(--fg-accent) focus-visible:outline-ring shrink-0 rounded-xs font-medium underline-offset-4 hover:underline focus-visible:outline-2 focus-visible:outline-offset-2';
</script>

<svelte:head>
	<title>{m.overview()}</title>
</svelte:head>

{#snippet card(id: string, title: string, content: Snippet, className: string, action?: Snippet)}
	<section aria-labelledby={id} class={['bg-surface min-w-0 rounded-lg border', className]}>
		<div class="flex min-h-14 items-center justify-between gap-4 border-b px-5 py-3">
			<h2 {id} class="text-title text-fg">{title}</h2>
			{@render action?.()}
		</div>
		{@render content()}
	</section>
{/snippet}

{#snippet totalsContent()}
	<dl class="flex flex-wrap gap-x-12 gap-y-4 px-5 py-5">
		{#each totals as total (total.href)}
			<div class="flex flex-col gap-1">
				<dt class="text-caption text-fg-muted font-medium">{total.label}</dt>
				<dd>
					<a
						href={total.href}
						aria-label="{total.label}: {total.count}"
						class="text-fg focus-visible:outline-ring rounded-xs text-[32px] leading-10 font-semibold tabular-nums transition-colors duration-(--dur-fast) hover:text-(--fg-accent) focus-visible:outline-2 focus-visible:outline-offset-2"
					>
						{total.count}
					</a>
				</dd>
			</div>
		{/each}
	</dl>
{/snippet}

{#snippet statusContent()}
	<div class="flex flex-col gap-2 px-5 py-5">
		<p class="text-caption text-fg-muted font-medium tabular-nums">
			Pocket ID {version.currentVersion}
		</p>
		<Badge variant={updateAvailable ? 'warning' : 'success'}>
			{updateAvailable ? m.update_available() : m.up_to_date()}
		</Badge>
	</div>
{/snippet}

{#snippet tasksContent()}
	{#if tasks.length === 0}
		<p class="text-control text-fg-muted px-5 py-5">{m.no_tasks()}</p>
	{:else}
		<ul>
			{#each tasks as task (task.text)}
				<li
					class="flex min-h-(--row-2line) items-center gap-x-4 gap-y-1 border-b px-5 py-3 last:border-b-0 max-sm:flex-wrap"
				>
					<span class="w-20 shrink-0"><Badge>{task.type}</Badge></span>
					<span class="text-control text-fg min-w-0 flex-1 max-sm:order-last max-sm:basis-full">
						{task.text}
					</span>
					<a
						href={task.href}
						target={task.external ? '_blank' : undefined}
						rel={task.external ? 'noopener noreferrer' : undefined}
						aria-label="{m.view()}: {task.text}"
						class={[link, 'max-sm:ms-auto']}
					>
						{m.view()}
					</a>
				</li>
			{/each}
		</ul>
	{/if}
{/snippet}

{#snippet activityLink()}
	<a href="/settings/audit-log/global" class={link}>{m.view_all()}</a>
{/snippet}

{#snippet activityContent()}
	{#if data.activity.length === 0}
		<p class="text-control text-fg-muted px-5 py-5">{m.no_activity_yet()}</p>
	{:else}
		<ul>
			{#each data.activity as log (log.id)}
				<li
					class="flex min-h-(--row-2line) items-center justify-between gap-4 border-b px-5 py-2 last:border-b-0"
				>
					<span class="flex min-w-0 flex-col">
						<span class="text-control text-fg truncate font-medium">
							{translateAuditLogEvent(log.event)}
						</span>
						<span class="text-caption text-fg-muted truncate">
							{[log.username || log.actorName, log.data?.clientName].filter(Boolean).join(' · ')}
						</span>
					</span>
					<time datetime={log.createdAt} class="text-caption text-fg-muted shrink-0">
						{formatRelativeTime(log.createdAt)}
					</time>
				</li>
			{/each}
		</ul>
	{/if}
{/snippet}

<PageHeader
	title={m.overview()}
	description={m.overview_page_description({ appName: $appConfigStore.appName })}
/>

<div class="mt-4 grid gap-4 lg:grid-cols-3">
	{@render card('overview-totals', m.at_a_glance(), totalsContent, 'lg:col-span-2')}
	{@render card('overview-status', m.status(), statusContent, '')}
	{@render card('overview-tasks', m.tasks(), tasksContent, 'lg:col-span-3')}
	{@render card(
		'overview-activity',
		m.recent_activity(),
		activityContent,
		'lg:col-span-3',
		activityLink
	)}
</div>
