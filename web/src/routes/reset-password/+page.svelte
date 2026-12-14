<script lang="ts">
	import { enhance } from '$app/forms';
	import type { PageData } from './$types';

	let { data, form }: { data: PageData; form: any } = $props();
</script>

<svelte:head>
	<title>Reset Password - RepEngine</title>
</svelte:head>

<div class="min-h-screen bg-background flex items-center justify-center relative overflow-hidden px-4 py-8 sm:px-0 text-on-background">
	<!-- Background Ambient Glow -->
	<div class="absolute top-0 right-0 w-full h-full overflow-hidden pointer-events-none z-0">
		<div class="absolute top-[-20%] right-[-10%] w-[800px] h-[800px] rounded-full bg-primary-container opacity-5 blur-[120px]"></div>
	</div>

	<main class="relative z-10 w-full max-w-md">
		<div class="bg-surface-container-high/90 backdrop-blur-md rounded-2xl p-6 sm:p-8 shadow-[0_32px_64px_rgba(14,13,25,0.12)] ring-1 ring-outline-variant/20">
			<div class="text-center mb-6">
				<h1 class="font-headline text-3xl font-bold text-on-surface tracking-tight">
					RepEngine
				</h1>
				<p class="text-on-surface-variant text-xs mt-1.5 font-label tracking-widest uppercase">The Kinetic Routine Studio</p>
			</div>

			<a href="/login" class="inline-flex items-center gap-1.5 text-xs font-bold uppercase tracking-[0.18em] text-tertiary hover:underline">
				<span class="material-symbols-outlined text-sm">arrow_back</span>
				Back to login
			</a>

			<div class="mt-4 mb-5">
				<h2 class="font-headline text-xl font-bold tracking-tight text-on-surface">Reset password</h2>
				<p class="mt-1 text-xs text-on-surface-variant">Enter the reset token and choose a new password.</p>
			</div>

			<form method="POST" action="?/reset" class="space-y-4" use:enhance>
				<div>
					<label class="block text-xs font-label text-on-surface-variant uppercase tracking-widest mb-1.5" for="token">
						Token
					</label>
					<div class="relative">
						<span class="material-symbols-outlined absolute left-3.5 top-1/2 -translate-y-1/2 text-on-surface-variant text-[20px]">vpn_key</span>
						<input
							id="token"
							name="token"
							type="text"
							value={form?.token ?? data.token}
							class="w-full bg-surface-container-highest border border-outline-variant/20 rounded-xl py-3 pl-11 pr-4 text-sm text-on-surface placeholder:text-on-surface-variant/40 focus:border-primary focus:ring-1 focus:ring-primary focus:outline-none transition-all"
							required
						/>
					</div>
				</div>

				<div>
					<label class="block text-xs font-label text-on-surface-variant uppercase tracking-widest mb-1.5" for="new_password">
						New password
					</label>
					<div class="relative">
						<span class="material-symbols-outlined absolute left-3.5 top-1/2 -translate-y-1/2 text-on-surface-variant text-[20px]">lock</span>
						<input
							id="new_password"
							name="new_password"
							type="password"
							autocomplete="new-password"
							placeholder="••••••••"
							class="w-full bg-surface-container-highest border border-outline-variant/20 rounded-xl py-3 pl-11 pr-4 text-sm text-on-surface placeholder:text-on-surface-variant/40 focus:border-primary focus:ring-1 focus:ring-primary focus:outline-none transition-all"
							required
						/>
					</div>
				</div>

				{#if form?.message}
					<div class="rounded-xl border border-error/30 bg-error/10 p-3 text-center text-xs text-error font-medium">
						{form.message}
					</div>
				{/if}

				<button
					class="btn-primary-gradient w-full font-headline font-bold text-sm py-3.5 px-6 rounded-xl shadow-lg shadow-primary/20 hover:brightness-110 active:scale-[0.98] transition-all flex justify-center items-center gap-2 cursor-pointer"
					type="submit"
				>
					<span class="material-symbols-outlined text-[20px]">lock_reset</span>
					Reset password
				</button>
			</form>
		</div>
	</main>
</div>
