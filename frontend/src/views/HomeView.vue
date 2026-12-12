<template>
  <!-- Mode 1: custom home content (URL) → full-page iframe -->
  <iframe
    v-if="hasHomeContent && isHomeContentUrl"
    :src="homeContent.trim()"
    class="h-screen w-full border-0"
    title="Home"
  />

  <!-- Mode 1: custom home content (HTML) — admin-only setting, XSS risk accepted -->
  <div v-else-if="hasHomeContent" v-html="homeContent" />

  <!-- Mode 2: compact home -->
  <div
    v-else-if="compactHomeEnabled"
    data-testid="compact-home"
    class="flex min-h-screen flex-col bg-[#FAF9F6] text-[#12141A] antialiased dark:bg-[#06070A] dark:text-[#F3F1EA]"
  >
    <header class="border-b border-[#12141A]/5 dark:border-white/5">
      <div class="mx-auto flex h-16 max-w-6xl items-center justify-between px-6">
        <div class="flex items-center gap-3">
          <img v-if="siteLogo" :src="siteLogo" :alt="siteName" class="h-8 w-8 rounded-lg object-contain" />
          <span class="text-lg font-semibold tracking-tight">{{ siteName }}</span>
        </div>
        <div class="flex items-center gap-2 sm:gap-3">
          <LocaleSwitcher />
          <a
            v-if="docUrl"
            :href="docUrl"
            target="_blank"
            rel="noopener noreferrer"
            class="hidden text-sm text-[#12141A]/60 transition-colors hover:text-[#12141A] dark:text-[#F3F1EA]/60 dark:hover:text-[#F3F1EA] sm:inline-flex"
          >
            {{ t('home.docs') }}
          </a>
          <router-link
            v-if="showModelPlazaEntry"
            to="/model-plaza"
            class="hidden text-sm text-[#12141A]/60 transition-colors hover:text-[#12141A] dark:text-[#F3F1EA]/60 dark:hover:text-[#F3F1EA] sm:inline-flex"
          >
            {{ t('nav.modelPlaza') }}
          </router-link>
          <button
            type="button"
            class="inline-flex h-9 w-9 items-center justify-center rounded-lg text-[#12141A]/60 transition-colors hover:bg-[#12141A]/5 hover:text-[#12141A] dark:text-[#F3F1EA]/60 dark:hover:bg-white/5 dark:hover:text-[#F3F1EA]"
            :aria-label="isDark ? t('home.switchToLight') : t('home.switchToDark')"
            @click="toggleTheme"
          >
            <Icon :name="isDark ? 'sun' : 'moon'" size="sm" />
          </button>
          <router-link
            :to="isAuthenticated ? dashboardPath : '/login'"
            class="inline-flex min-h-9 items-center justify-center rounded-lg bg-[#12141A] px-4 py-2 text-sm font-medium text-[#FAF9F6] transition-opacity hover:opacity-80 dark:bg-[#F3F1EA] dark:text-[#06070A]"
          >
            {{ isAuthenticated ? t('home.goToDashboard') : t('home.login') }}
          </router-link>
        </div>
      </div>
    </header>

    <main class="flex flex-1 flex-col items-center justify-center px-6 py-20 text-center">
      <img v-if="siteLogo" :src="siteLogo" :alt="siteName" class="mb-8 h-20 w-20 rounded-2xl object-contain" />
      <h1 class="mb-4 text-4xl font-bold tracking-[-0.03em] md:text-5xl">{{ siteName }}</h1>
      <p class="mb-10 max-w-xl text-lg text-[#12141A]/60 dark:text-[#F3F1EA]/60">
        {{ siteSubtitle }}
      </p>
      <router-link
        :to="isAuthenticated ? dashboardPath : '/login'"
        class="inline-flex min-h-11 items-center justify-center gap-2 rounded-xl bg-[#12141A] px-8 py-3 text-base font-semibold text-[#FAF9F6] transition-opacity hover:opacity-80 dark:bg-[#F3F1EA] dark:text-[#06070A]"
      >
        {{ isAuthenticated ? t('home.goToDashboard') : t('home.getStarted') }}
        <Icon name="arrowRight" size="md" :stroke-width="2" />
      </router-link>
    </main>

    <footer class="border-t border-[#12141A]/5 px-6 py-6 dark:border-white/5">
      <p class="text-center text-sm text-[#12141A]/50 dark:text-[#F3F1EA]/50">
        &copy; {{ currentYear }} {{ siteName }}. {{ t('home.footer.allRightsReserved') }}
      </p>
    </footer>
  </div>

  <!-- Mode 3: default marketing home (tkapicode-style layout) -->
  <div
    v-else
    class="relative min-h-screen bg-[#FAF9F6] text-[#12141A] antialiased dark:bg-[#06070A] dark:text-[#F3F1EA]"
  >
    <!-- Aurora + grid background -->
    <div class="pointer-events-none absolute inset-x-0 top-0 h-[820px] overflow-hidden" aria-hidden="true">
      <div class="aurora"></div>
      <div class="grid-overlay"></div>
    </div>

    <!-- Sticky header -->
    <header
      class="sticky top-0 z-50 border-b border-[#12141A]/5 bg-[#FAF9F6]/80 backdrop-blur-md dark:border-white/5 dark:bg-[#06070A]/80"
    >
      <div class="mx-auto flex h-16 max-w-6xl items-center justify-between px-6">
        <div class="flex items-center gap-3">
          <img :src="siteLogo || '/logo.svg'" :alt="siteName" class="h-8 w-8 rounded-lg object-contain" />
          <span class="text-lg font-semibold tracking-tight">{{ siteName }}</span>
          <span
            class="hidden rounded-full border border-[#C9A96A]/40 px-2.5 py-0.5 text-[10px] font-medium tracking-[0.2em] text-[#C9A96A] md:inline-block"
          >
            AI API GATEWAY
          </span>
        </div>
        <nav class="flex items-center gap-2 sm:gap-3">
          <a
            v-if="docUrl"
            :href="docUrl"
            target="_blank"
            rel="noopener noreferrer"
            class="hidden items-center text-sm text-[#12141A]/60 transition-colors hover:text-[#12141A] dark:text-[#F3F1EA]/60 dark:hover:text-[#F3F1EA] md:inline-flex"
          >
            {{ t('home.docs') }}
          </a>
          <router-link
            v-if="showModelPlazaEntry"
            to="/model-plaza"
            class="hidden items-center text-sm text-[#12141A]/60 transition-colors hover:text-[#12141A] dark:text-[#F3F1EA]/60 dark:hover:text-[#F3F1EA] md:inline-flex"
          >
            {{ t('nav.modelPlaza') }}
          </router-link>
          <button
            type="button"
            class="inline-flex h-9 w-9 items-center justify-center rounded-lg text-[#12141A]/60 transition-colors hover:bg-[#12141A]/5 hover:text-[#12141A] dark:text-[#F3F1EA]/60 dark:hover:bg-white/5 dark:hover:text-[#F3F1EA]"
            :aria-label="isDark ? t('home.switchToLight') : t('home.switchToDark')"
            @click="toggleTheme"
          >
            <Icon :name="isDark ? 'sun' : 'moon'" size="sm" />
          </button>
          <router-link
            v-if="!isAuthenticated"
            to="/login"
            class="hidden items-center text-sm text-[#12141A]/70 transition-colors hover:text-[#12141A] dark:text-[#F3F1EA]/70 dark:hover:text-[#F3F1EA] sm:inline-flex"
          >
            {{ t('home.login') }}
          </router-link>
          <router-link
            :to="isAuthenticated ? dashboardPath : '/register'"
            class="inline-flex min-h-9 items-center justify-center rounded-lg bg-gradient-to-r from-[#C9A96A] to-[#B8905A] px-4 py-2 text-sm font-semibold text-[#06070A] transition-all hover:brightness-110"
          >
            {{ isAuthenticated ? t('home.goToDashboard') : t('home.getStarted') }}
          </router-link>
        </nav>
      </div>
    </header>

    <main class="relative">
      <!-- Hero: two columns -->
      <section class="px-6 pb-16 pt-16 md:pt-24">
        <div class="mx-auto grid max-w-6xl items-center gap-12 lg:grid-cols-2 lg:gap-16">
          <div>
            <span
              class="inline-flex items-center gap-2 rounded-full border border-[#C9A96A]/40 bg-[#C9A96A]/10 px-4 py-1.5 text-sm font-medium text-[#C9A96A]"
            >
              <span class="h-1.5 w-1.5 rounded-full bg-[#C9A96A]"></span>
              {{ t('home.heroSubtitle') }}
            </span>
            <h1 class="mt-6 text-[2.6rem] font-bold leading-[1.05] tracking-[-0.03em] sm:text-5xl lg:text-[3.35rem]">
              {{ siteName }}
            </h1>
            <p class="mt-6 max-w-xl text-base leading-relaxed text-[#12141A]/60 dark:text-[#F3F1EA]/60 md:text-lg">
              {{ t('home.heroDescription') }}
            </p>
            <div class="mt-8 flex flex-wrap items-center gap-4">
              <router-link
                :to="isAuthenticated ? dashboardPath : '/register'"
                class="inline-flex min-h-11 items-center justify-center gap-2 rounded-xl bg-gradient-to-r from-[#C9A96A] to-[#B8905A] px-8 py-3 text-base font-semibold text-[#06070A] shadow-lg shadow-[#C9A96A]/25 transition-all hover:shadow-xl hover:shadow-[#C9A96A]/30 hover:brightness-110"
              >
                {{ isAuthenticated ? t('home.goToDashboard') : t('home.cta.button') }}
                <Icon name="arrowRight" size="md" :stroke-width="2" />
              </router-link>
              <a
                v-if="docUrl"
                :href="docUrl"
                target="_blank"
                rel="noopener noreferrer"
                class="inline-flex min-h-11 items-center justify-center gap-2 rounded-xl border border-[#12141A]/15 px-6 py-3 text-base font-medium text-[#12141A]/80 transition-colors hover:border-[#C9A96A]/50 hover:text-[#12141A] dark:border-white/15 dark:text-[#F3F1EA]/80 dark:hover:border-[#C9A96A]/50 dark:hover:text-[#F3F1EA]"
              >
                {{ t('home.viewDocs') }}
                <Icon name="book" size="md" :stroke-width="2" />
              </a>
            </div>
            <div class="mt-10 flex flex-wrap gap-3">
              <span
                class="inline-flex items-center gap-2 rounded-full border border-[#12141A]/10 bg-white/60 px-4 py-1.5 text-xs font-medium text-[#12141A]/70 dark:border-white/10 dark:bg-white/[0.03] dark:text-[#F3F1EA]/70"
              >
                <span class="h-1.5 w-1.5 rounded-full bg-[#C9A96A]"></span>
                {{ t('home.tags.subscriptionToApi') }}
              </span>
              <span
                class="inline-flex items-center gap-2 rounded-full border border-[#12141A]/10 bg-white/60 px-4 py-1.5 text-xs font-medium text-[#12141A]/70 dark:border-white/10 dark:bg-white/[0.03] dark:text-[#F3F1EA]/70"
              >
                <span class="h-1.5 w-1.5 rounded-full bg-[#C9A96A]"></span>
                {{ t('home.tags.stickySession') }}
              </span>
              <span
                class="inline-flex items-center gap-2 rounded-full border border-[#12141A]/10 bg-white/60 px-4 py-1.5 text-xs font-medium text-[#12141A]/70 dark:border-white/10 dark:bg-white/[0.03] dark:text-[#F3F1EA]/70"
              >
                <span class="h-1.5 w-1.5 rounded-full bg-[#C9A96A]"></span>
                {{ t('home.tags.realtimeBilling') }}
              </span>
            </div>
          </div>

          <div class="relative flex justify-center lg:justify-end">
            <div class="terminal-container">
              <div class="terminal-window">
                <div class="terminal-header">
                  <div class="terminal-buttons">
                    <span class="btn-close"></span>
                    <span class="btn-minimize"></span>
                    <span class="btn-maximize"></span>
                  </div>
                  <span class="terminal-title">{{ siteName }} — api gateway</span>
                </div>
                <div class="terminal-body">
                  <div class="code-line line-1">
                    <span class="code-prompt">$</span>
                    <span class="code-cmd">curl</span>
                    <span class="code-url">/v1/chat/completions</span>
                  </div>
                  <div class="code-line line-2">
                    <span class="code-flag">-H</span>
                    <span class="code-comment">Authorization: Bearer sk-•••••</span>
                    <span class="code-flag">-d</span>
                    <span class="code-comment">model: claude-sonnet-4</span>
                  </div>
                  <div class="code-line line-3">
                    <span class="code-success">✓ 200 OK · 312ms</span>
                  </div>
                  <div class="code-line line-4">
                    <span class="code-response">"Hello, {{ siteName }}"</span>
                    <span class="cursor"></span>
                  </div>
                </div>
              </div>
              <div class="floating-chip">
                <span class="chip-dot"></span>
                <span>ALL SYSTEMS OPERATIONAL</span>
              </div>
            </div>
          </div>
        </div>
      </section>

      <!-- Gold rule divider -->
      <div class="mx-auto max-w-6xl px-6">
        <div class="gold-rule"></div>
      </div>

            <!-- Providers: dynamic grid (from model plaza API, static fallback) -->
      <section class="px-6 py-16">
        <div class="mx-auto max-w-6xl">
          <div class="mb-10 text-center">
            <h2 class="text-2xl font-bold tracking-tight md:text-3xl">{{ t('home.providers.title') }}</h2>
            <p class="mt-3 text-sm text-[#12141A]/60 dark:text-[#F3F1EA]/60 md:text-base">
              {{ t('home.providers.description') }}
            </p>
          </div>
          <div class="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-5">
            <div
              v-for="provider in displayProviders"
              :key="provider.name"
              class="rounded-2xl border border-[#12141A]/10 bg-white/60 p-6 text-center transition-colors hover:border-[#C9A96A]/40 dark:border-white/10 dark:bg-white/[0.03]"
            >
              <div
                class="mx-auto mb-4 flex h-12 w-12 items-center justify-center rounded-xl bg-gradient-to-br text-lg font-bold text-white"
                :class="provider.gradient"
              >
                {{ provider.letter }}
              </div>
              <h3 class="text-base font-semibold">{{ provider.name }}</h3>
              <span
                class="mt-3 inline-flex items-center gap-1.5 rounded-full bg-emerald-500/10 px-2.5 py-1 text-xs font-medium text-emerald-600 dark:text-emerald-400"
              >
                <span class="h-1.5 w-1.5 rounded-full bg-emerald-500"></span>
                {{ t('home.providers.supported') }}
              </span>
            </div>
            <div
              class="rounded-2xl border border-dashed border-[#12141A]/15 p-6 text-center dark:border-white/15"
            >
              <div
                class="mx-auto mb-4 flex h-12 w-12 items-center justify-center rounded-xl bg-[#12141A]/5 text-lg font-bold text-[#12141A]/40 dark:bg-white/5 dark:text-[#F3F1EA]/40"
              >
                +
              </div>
              <h3 class="text-base font-semibold">{{ t('home.providers.more') }}</h3>
              <span
                class="mt-3 inline-flex items-center gap-1.5 rounded-full bg-[#12141A]/5 px-2.5 py-1 text-xs font-medium text-[#12141A]/50 dark:bg-white/5 dark:text-[#F3F1EA]/50"
              >
                {{ t('home.providers.soon') }}
              </span>
            </div>
          </div>
        </div>
      </section>
<!-- Pain points: 4 cards with 0X numbering -->
      <section class="px-6 py-16">
        <div class="mx-auto max-w-6xl">
          <h2 class="mb-10 text-center text-2xl font-bold tracking-tight md:text-3xl">
            {{ t('home.painPoints.title') }}
          </h2>
          <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
            <div
              class="rounded-2xl border border-[#12141A]/10 bg-white/60 p-6 transition-colors hover:border-[#C9A96A]/40 dark:border-white/10 dark:bg-white/[0.03]"
            >
              <span class="font-mono text-sm font-semibold tracking-widest text-[#C9A96A]">01</span>
              <h3 class="mt-4 text-base font-semibold">{{ t('home.painPoints.items.expensive.title') }}</h3>
              <p class="mt-2 text-sm leading-relaxed text-[#12141A]/60 dark:text-[#F3F1EA]/60">
                {{ t('home.painPoints.items.expensive.desc') }}
              </p>
            </div>
            <div
              class="rounded-2xl border border-[#12141A]/10 bg-white/60 p-6 transition-colors hover:border-[#C9A96A]/40 dark:border-white/10 dark:bg-white/[0.03]"
            >
              <span class="font-mono text-sm font-semibold tracking-widest text-[#C9A96A]">02</span>
              <h3 class="mt-4 text-base font-semibold">{{ t('home.painPoints.items.complex.title') }}</h3>
              <p class="mt-2 text-sm leading-relaxed text-[#12141A]/60 dark:text-[#F3F1EA]/60">
                {{ t('home.painPoints.items.complex.desc') }}
              </p>
            </div>
            <div
              class="rounded-2xl border border-[#12141A]/10 bg-white/60 p-6 transition-colors hover:border-[#C9A96A]/40 dark:border-white/10 dark:bg-white/[0.03]"
            >
              <span class="font-mono text-sm font-semibold tracking-widest text-[#C9A96A]">03</span>
              <h3 class="mt-4 text-base font-semibold">{{ t('home.painPoints.items.unstable.title') }}</h3>
              <p class="mt-2 text-sm leading-relaxed text-[#12141A]/60 dark:text-[#F3F1EA]/60">
                {{ t('home.painPoints.items.unstable.desc') }}
              </p>
            </div>
            <div
              class="rounded-2xl border border-[#12141A]/10 bg-white/60 p-6 transition-colors hover:border-[#C9A96A]/40 dark:border-white/10 dark:bg-white/[0.03]"
            >
              <span class="font-mono text-sm font-semibold tracking-widest text-[#C9A96A]">04</span>
              <h3 class="mt-4 text-base font-semibold">{{ t('home.painPoints.items.noControl.title') }}</h3>
              <p class="mt-2 text-sm leading-relaxed text-[#12141A]/60 dark:text-[#F3F1EA]/60">
                {{ t('home.painPoints.items.noControl.desc') }}
              </p>
            </div>
          </div>
        </div>
      </section>

      <!-- Features: 3 cards -->
      <section class="px-6 py-16">
        <div class="mx-auto max-w-6xl">
          <div class="mb-10 text-center">
            <h2 class="text-2xl font-bold tracking-tight md:text-3xl">{{ t('home.solutions.title') }}</h2>
            <p class="mt-3 text-sm text-[#12141A]/60 dark:text-[#F3F1EA]/60 md:text-base">
              {{ t('home.solutions.subtitle') }}
            </p>
          </div>
          <div class="grid gap-4 md:grid-cols-3">
            <div
              class="rounded-2xl border border-[#12141A]/10 bg-white/60 p-8 transition-colors hover:border-[#C9A96A]/40 dark:border-white/10 dark:bg-white/[0.03]"
            >
              <div
                class="mb-5 inline-flex h-11 w-11 items-center justify-center rounded-xl bg-[#C9A96A]/10 text-[#C9A96A]"
              >
                <Icon name="swap" size="md" />
              </div>
              <h3 class="mb-3 text-lg font-semibold">{{ t('home.features.unifiedGateway') }}</h3>
              <p class="text-sm leading-relaxed text-[#12141A]/60 dark:text-[#F3F1EA]/60">
                {{ t('home.features.unifiedGatewayDesc') }}
              </p>
            </div>
            <div
              class="rounded-2xl border border-[#12141A]/10 bg-white/60 p-8 transition-colors hover:border-[#C9A96A]/40 dark:border-white/10 dark:bg-white/[0.03]"
            >
              <div
                class="mb-5 inline-flex h-11 w-11 items-center justify-center rounded-xl bg-[#C9A96A]/10 text-[#C9A96A]"
              >
                <Icon name="server" size="md" />
              </div>
              <h3 class="mb-3 text-lg font-semibold">{{ t('home.features.multiAccount') }}</h3>
              <p class="text-sm leading-relaxed text-[#12141A]/60 dark:text-[#F3F1EA]/60">
                {{ t('home.features.multiAccountDesc') }}
              </p>
            </div>
            <div
              class="rounded-2xl border border-[#12141A]/10 bg-white/60 p-8 transition-colors hover:border-[#C9A96A]/40 dark:border-white/10 dark:bg-white/[0.03]"
            >
              <div
                class="mb-5 inline-flex h-11 w-11 items-center justify-center rounded-xl bg-[#C9A96A]/10 text-[#C9A96A]"
              >
                <Icon name="chart" size="md" />
              </div>
              <h3 class="mb-3 text-lg font-semibold">{{ t('home.features.balanceQuota') }}</h3>
              <p class="text-sm leading-relaxed text-[#12141A]/60 dark:text-[#F3F1EA]/60">
                {{ t('home.features.balanceQuotaDesc') }}
              </p>
            </div>
          </div>
        </div>
      </section>

      <!-- Comparison table: official vs us -->
      <section class="px-6 py-16">
        <div class="mx-auto max-w-4xl">
          <h2 class="mb-10 text-center text-2xl font-bold tracking-tight md:text-3xl">
            {{ t('home.comparison.title') }}
          </h2>
          <div
            class="overflow-hidden rounded-2xl border border-[#12141A]/10 bg-white/60 dark:border-white/10 dark:bg-white/[0.03]"
          >
            <table class="w-full text-left text-sm">
              <thead>
                <tr class="border-b border-[#12141A]/10 dark:border-white/10">
                  <th class="px-5 py-4 font-medium text-[#12141A]/60 dark:text-[#F3F1EA]/60">
                    {{ t('home.comparison.headers.feature') }}
                  </th>
                  <th class="px-5 py-4 font-medium text-[#12141A]/60 dark:text-[#F3F1EA]/60">
                    {{ t('home.comparison.headers.official') }}
                  </th>
                  <th class="px-5 py-4 font-semibold text-[#C9A96A]">
                    {{ t('home.comparison.headers.us') }}
                  </th>
                </tr>
              </thead>
              <tbody>
                <tr class="border-b border-[#12141A]/5 dark:border-white/5">
                  <td class="px-5 py-4 font-medium">{{ t('home.comparison.items.pricing.feature') }}</td>
                  <td class="px-5 py-4 text-[#12141A]/60 dark:text-[#F3F1EA]/60">
                    {{ t('home.comparison.items.pricing.official') }}
                  </td>
                  <td class="px-5 py-4 font-medium">{{ t('home.comparison.items.pricing.us') }}</td>
                </tr>
                <tr class="border-b border-[#12141A]/5 dark:border-white/5">
                  <td class="px-5 py-4 font-medium">{{ t('home.comparison.items.models.feature') }}</td>
                  <td class="px-5 py-4 text-[#12141A]/60 dark:text-[#F3F1EA]/60">
                    {{ t('home.comparison.items.models.official') }}
                  </td>
                  <td class="px-5 py-4 font-medium">{{ t('home.comparison.items.models.us') }}</td>
                </tr>
                <tr class="border-b border-[#12141A]/5 dark:border-white/5">
                  <td class="px-5 py-4 font-medium">{{ t('home.comparison.items.management.feature') }}</td>
                  <td class="px-5 py-4 text-[#12141A]/60 dark:text-[#F3F1EA]/60">
                    {{ t('home.comparison.items.management.official') }}
                  </td>
                  <td class="px-5 py-4 font-medium">{{ t('home.comparison.items.management.us') }}</td>
                </tr>
                <tr class="border-b border-[#12141A]/5 dark:border-white/5">
                  <td class="px-5 py-4 font-medium">{{ t('home.comparison.items.stability.feature') }}</td>
                  <td class="px-5 py-4 text-[#12141A]/60 dark:text-[#F3F1EA]/60">
                    {{ t('home.comparison.items.stability.official') }}
                  </td>
                  <td class="px-5 py-4 font-medium">{{ t('home.comparison.items.stability.us') }}</td>
                </tr>
                <tr>
                  <td class="px-5 py-4 font-medium">{{ t('home.comparison.items.control.feature') }}</td>
                  <td class="px-5 py-4 text-[#12141A]/60 dark:text-[#F3F1EA]/60">
                    {{ t('home.comparison.items.control.official') }}
                  </td>
                  <td class="px-5 py-4 font-medium">{{ t('home.comparison.items.control.us') }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </section>

      <!-- CTA panel -->
      <section class="px-6 py-16">
        <div
          class="mx-auto max-w-4xl rounded-3xl border border-[#C9A96A]/25 bg-gradient-to-br from-[#C9A96A]/10 via-transparent to-[#C9A96A]/5 p-10 text-center md:p-16"
        >
          <h2 class="mb-4 text-2xl font-bold md:text-3xl">{{ t('home.cta.title') }}</h2>
          <p class="mb-8 text-sm text-[#12141A]/60 dark:text-[#F3F1EA]/60 md:text-base">
            {{ t('home.cta.description') }}
          </p>
          <router-link
            :to="isAuthenticated ? dashboardPath : '/register'"
            class="inline-flex min-h-11 items-center justify-center gap-2 rounded-xl bg-gradient-to-r from-[#C9A96A] to-[#B8905A] px-8 py-3 text-base font-semibold text-[#06070A] shadow-lg shadow-[#C9A96A]/25 transition-all hover:shadow-xl hover:shadow-[#C9A96A]/30 hover:brightness-110"
          >
            {{ isAuthenticated ? t('home.goToDashboard') : t('home.cta.button') }}
            <Icon name="arrowRight" size="md" :stroke-width="2" />
          </router-link>
        </div>
      </section>
    </main>

    <!-- Footer -->
    <footer class="relative border-t border-[#12141A]/5 px-6 py-8 dark:border-white/5">
      <div
        class="mx-auto flex max-w-6xl flex-col items-center justify-center gap-4 text-center sm:flex-row sm:justify-between sm:text-left"
      >
        <p class="text-sm text-[#12141A]/50 dark:text-[#F3F1EA]/50">
          &copy; {{ currentYear }} {{ siteName }}. {{ t('home.footer.allRightsReserved') }}
        </p>
        <div class="flex items-center gap-4">
          <a
            v-if="docUrl"
            :href="docUrl"
            target="_blank"
            rel="noopener noreferrer"
            class="text-sm text-[#12141A]/50 transition-colors hover:text-[#12141A] dark:text-[#F3F1EA]/50 dark:hover:text-[#F3F1EA]"
          >
            {{ t('home.docs') }}
          </a>
          <a
            :href="githubUrl"
            target="_blank"
            rel="noopener noreferrer"
            class="text-sm text-[#12141A]/50 transition-colors hover:text-[#12141A] dark:text-[#F3F1EA]/50 dark:hover:text-[#F3F1EA]"
          >
            GitHub
          </a>
        </div>
      </div>
    </footer>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore, useAppStore } from '@/stores'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import Icon from '@/components/icons/Icon.vue'
import { sanitizeUrl } from '@/utils/url'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'

const { t } = useI18n()

const authStore = useAuthStore()
const appStore = useAppStore()

// Site settings - directly from appStore (already initialized from injected config)
const siteName = computed(() => appStore.cachedPublicSettings?.site_name || appStore.siteName || '凉薄Ai')
const siteLogo = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.site_logo || appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const siteSubtitle = computed(() => appStore.cachedPublicSettings?.site_subtitle || '一个密钥，畅用所有 AI 模型')
const docUrl = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.doc_url || appStore.docUrl || ''))
const homeContent = computed(() => appStore.cachedPublicSettings?.home_content || '')
const hasHomeContent = computed(() => homeContent.value.trim().length > 0)
const compactHomeEnabled = computed(() => appStore.cachedPublicSettings?.compact_home_enabled === true)
const modelPlazaEnabled = computed(() => isFeatureFlagEnabled(FeatureFlags.modelPlaza))

// Dynamic providers: derive supported AI platforms from the public model plaza API
interface ProviderCard {
  name: string
  letter: string
  gradient: string
}

const providerMeta: Record<string, ProviderCard> = {
  anthropic: { name: 'Claude', letter: 'C', gradient: 'from-orange-400 to-orange-600' },
  openai: { name: 'GPT', letter: 'G', gradient: 'from-emerald-400 to-emerald-600' },
  gemini: { name: 'Gemini', letter: 'G', gradient: 'from-sky-400 to-blue-600' },
  antigravity: { name: 'Antigravity', letter: 'A', gradient: 'from-pink-400 to-rose-600' },
  grok: { name: 'Grok', letter: 'G', gradient: 'from-slate-400 to-slate-600' },
  openrouter: { name: 'OpenRouter', letter: 'O', gradient: 'from-indigo-400 to-violet-600' },
}

const defaultProviders: ProviderCard[] = [
  providerMeta.anthropic,
  providerMeta.openai,
  providerMeta.gemini,
  providerMeta.antigravity,
]

const dynamicProviders = ref<ProviderCard[]>([])
const displayProviders = computed(() =>
  dynamicProviders.value.length > 0 ? dynamicProviders.value : defaultProviders,
)

async function loadProviders() {
  if (!modelPlazaEnabled.value || typeof fetch !== 'function') return
  try {
    const res = await fetch('/api/v1/model-plaza')
    if (!res.ok) return
    const payload = await res.json()
    const groups = payload?.data?.groups ?? payload?.groups ?? []
    if (!Array.isArray(groups) || groups.length === 0) return
    const platforms = Array.from(
      new Set(
        groups
          .map((g: { platform?: string }) => g?.platform)
          .filter((platform: string | undefined): platform is string => Boolean(platform)),
      ),
    )
    dynamicProviders.value = platforms.map((platform: string) =>
      providerMeta[platform] ?? {
        name: platform.charAt(0).toUpperCase() + platform.slice(1),
        letter: platform.charAt(0).toUpperCase(),
        gradient: 'from-[#C9A96A] to-[#8B6F3E]',
      },
    )
  } catch {
    // Network or parse failure: keep the static provider list
  }
}

// Check if homeContent is a URL (for iframe display)
const isHomeContentUrl = computed(() => {
  const content = homeContent.value.trim()
  return content.startsWith('http://') || content.startsWith('https://')
})

// Theme
const isDark = ref(document.documentElement.classList.contains('dark'))

// GitHub URL
const githubUrl = 'https://github.com/InsaneUZI/LiangBoAi'

// Auth state
const isAuthenticated = computed(() => authStore.isAuthenticated)
const modelPlazaRequiresAuth = computed(
  () => appStore.cachedPublicSettings?.model_plaza_require_auth === true,
)
const showModelPlazaEntry = computed(
  () => modelPlazaEnabled.value && (isAuthenticated.value || !modelPlazaRequiresAuth.value),
)
const isAdmin = computed(() => authStore.isAdmin)
const dashboardPath = computed(() => (isAdmin.value ? '/admin/dashboard' : '/dashboard'))
// Current year for footer
const currentYear = computed(() => new Date().getFullYear())

// Toggle theme
function toggleTheme() {
  isDark.value = !isDark.value
  document.documentElement.classList.toggle('dark', isDark.value)
  localStorage.setItem('theme', isDark.value ? 'dark' : 'light')
}

// Initialize theme
function initTheme() {
  const savedTheme = localStorage.getItem('theme')
  if (
    savedTheme === 'dark' ||
    !savedTheme
  ) {
    isDark.value = true
    document.documentElement.classList.add('dark')
  }
}

onMounted(() => {
  initTheme()

  // Check auth state
  authStore.checkAuth()

  // Ensure public settings are loaded (will use cache if already loaded from injected config)
  if (!appStore.publicSettingsLoaded) {
    appStore.fetchPublicSettings()
  }

  loadProviders()
})
</script>

<style scoped>
/* Aurora background */
.aurora {
  position: absolute;
  inset: -20%;
  background:
    radial-gradient(640px circle at 15% 15%, rgba(59, 130, 246, 0.1), transparent 55%),
    radial-gradient(640px circle at 85% 10%, rgba(168, 85, 247, 0.08), transparent 55%),
    radial-gradient(720px circle at 50% 0%, rgba(201, 169, 106, 0.12), transparent 60%);
  filter: blur(48px);
}

:global(.dark) .aurora {
  background:
    radial-gradient(640px circle at 15% 15%, rgba(59, 130, 246, 0.14), transparent 55%),
    radial-gradient(640px circle at 85% 10%, rgba(168, 85, 247, 0.12), transparent 55%),
    radial-gradient(720px circle at 50% 0%, rgba(201, 169, 106, 0.14), transparent 60%);
}

/* Grid overlay */
.grid-overlay {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(to right, rgba(18, 20, 26, 0.05) 1px, transparent 1px),
    linear-gradient(to bottom, rgba(18, 20, 26, 0.05) 1px, transparent 1px);
  background-size: 56px 56px;
  -webkit-mask-image: radial-gradient(ellipse 90% 70% at 50% 0%, black 30%, transparent 100%);
  mask-image: radial-gradient(ellipse 90% 70% at 50% 0%, black 30%, transparent 100%);
}

:global(.dark) .grid-overlay {
  background-image:
    linear-gradient(to right, rgba(243, 241, 234, 0.05) 1px, transparent 1px),
    linear-gradient(to bottom, rgba(243, 241, 234, 0.05) 1px, transparent 1px);
}

/* Gold rule divider */
.gold-rule {
  height: 1px;
  background: linear-gradient(to right, transparent, rgba(201, 169, 106, 0.55), transparent);
}

/* Terminal Container */
.terminal-container {
  position: relative;
  display: inline-block;
}

/* Terminal Window */
.terminal-window {
  width: 420px;
  background: linear-gradient(145deg, #1e293b 0%, #0f172a 100%);
  border-radius: 14px;
  box-shadow:
    0 25px 50px -12px rgba(0, 0, 0, 0.4),
    0 0 0 1px rgba(255, 255, 255, 0.1),
    inset 0 1px 0 rgba(255, 255, 255, 0.1);
  overflow: hidden;
  transform: perspective(1000px) rotateX(2deg) rotateY(-2deg);
  transition: transform 0.3s ease;
}

.terminal-window:hover {
  transform: perspective(1000px) rotateX(0deg) rotateY(0deg) translateY(-4px);
}

/* Terminal Header */
.terminal-header {
  display: flex;
  align-items: center;
  padding: 12px 16px;
  background: rgba(30, 41, 59, 0.8);
  border-bottom: 1px solid rgba(255, 255, 255, 0.05);
}

.terminal-buttons {
  display: flex;
  gap: 8px;
}

.terminal-buttons span {
  width: 12px;
  height: 12px;
  border-radius: 50%;
}

.btn-close {
  background: #ef4444;
}

.btn-minimize {
  background: #eab308;
}

.btn-maximize {
  background: #22c55e;
}

.terminal-title {
  flex: 1;
  text-align: center;
  font-size: 12px;
  font-family: ui-monospace, monospace;
  color: #64748b;
  margin-right: 52px;
}

/* Terminal Body */
.terminal-body {
  padding: 20px 24px;
  font-family: ui-monospace, 'Fira Code', monospace;
  font-size: 14px;
  line-height: 2;
}

.code-line {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  opacity: 0;
  animation: line-appear 0.5s ease forwards;
}

.line-1 {
  animation-delay: 0.3s;
}

.line-2 {
  animation-delay: 1s;
}

.line-3 {
  animation-delay: 1.8s;
}

.line-4 {
  animation-delay: 2.5s;
}

@keyframes line-appear {
  from {
    opacity: 0;
    transform: translateY(5px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.code-prompt {
  color: #22c55e;
  font-weight: bold;
}

.code-cmd {
  color: #38bdf8;
}

.code-flag {
  color: #a78bfa;
}

.code-url {
  color: #14b8a6;
}

.code-comment {
  color: #64748b;
  font-style: italic;
}

.code-success {
  color: #22c55e;
  background: rgba(34, 197, 94, 0.15);
  padding: 2px 8px;
  border-radius: 4px;
  font-weight: 600;
}

.code-response {
  color: #fbbf24;
}

/* Blinking Cursor */
.cursor {
  display: inline-block;
  width: 8px;
  height: 16px;
  background: #22c55e;
  animation: blink 1s step-end infinite;
}

@keyframes blink {
  0%,
  50% {
    opacity: 1;
  }
  51%,
  100% {
    opacity: 0;
  }
}

/* Floating chip */
.floating-chip {
  position: absolute;
  bottom: -18px;
  left: -22px;
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 8px 14px;
  border-radius: 9999px;
  font-family: ui-monospace, 'Fira Code', monospace;
  font-size: 11px;
  letter-spacing: 0.08em;
  color: #4ade80;
  background: rgba(15, 23, 42, 0.92);
  border: 1px solid rgba(74, 222, 128, 0.3);
  box-shadow: 0 12px 32px rgba(0, 0, 0, 0.35);
  animation: chip-float 4s ease-in-out infinite;
}

.chip-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: #4ade80;
  box-shadow: 0 0 10px #4ade80;
}

@keyframes chip-float {
  0%,
  100% {
    transform: translateY(0);
  }
  50% {
    transform: translateY(-8px);
  }
}

/* Dark mode adjustments */
:global(.dark) .terminal-window {
  box-shadow:
    0 25px 50px -12px rgba(0, 0, 0, 0.6),
    0 0 0 1px rgba(201, 169, 106, 0.2),
    0 0 40px rgba(201, 169, 106, 0.1),
    inset 0 1px 0 rgba(255, 255, 255, 0.1);
}
</style>
