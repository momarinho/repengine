<script lang="ts">
	import { enhance } from '$app/forms';

	let { form } = $props();
</script>

<svelte:head>
	<title>Forgot Password - RepEngine</title>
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
				<h2 class="font-headline text-xl font-bold tracking-tight text-on-surface">Forgot password</h2>
				<p class="mt-1 text-xs text-on-surface-variant leading-relaxed">
					Request a reset link. In non-production environments the token is exposed below for manual testing.
				</p>
			</div>

			<form method="POST" action="?/request" class="space-y-4" use:enhance>
				<div>
					<label class="block text-xs font-label text-on-surface-variant uppercase tracking-widest mb-1.5" for="email">
						Email Address
					</label>
					<div class="relative">
						<span class="material-symbols-outlined absolute left-3.5 top-1/2 -translate-y-1/2 text-on-surface-variant text-[20px]">mail</span>
						<input
							id="email"
							name="email"
							type="email"
							autocomplete="email"
							placeholder="athlete@repengine.app"
							class="w-full bg-surface-container-highest border border-outline-variant/20 rounded-xl py-3 pl-11 pr-4 text-sm text-on-surface placeholder:text-on-surface-variant/40 focus:border-primary focus:ring-1 focus:ring-primary focus:outline-none transition-all"
							required
						/>
					</div>
				</div>

				{#if form?.message}
					<div class="rounded-xl border border-primary/25 bg-primary/10 px-4 py-3 text-xs text-on-surface">
						<p>{form.message}</p>
						{#if form.resetToken}
							<a href={`/reset-password?token=${encodeURIComponent(form.resetToken)}`} class="mt-2 inline-flex font-bold text-primary hover:underline">
								Open reset form
							</a>
						{/if}
					</div>
				{/if}

				<button
					class="btn-primary-gradient w-full font-headline font-bold text-sm py-3.5 px-6 rounded-xl shadow-lg shadow-primary/20 hover:brightness-110 active:scale-[0.98] transition-all flex justify-center items-center gap-2 cursor-pointer"
					type="submit"
				>
					<span class="material-symbols-outlined text-[20px]">key</span>
					Create reset link
				</button>
			</form>
		</div>
	</main>
</div>
