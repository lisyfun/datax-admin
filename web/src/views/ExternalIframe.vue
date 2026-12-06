<template>
  <div class="flex min-h-0 flex-1 flex-col gap-3">
    <!-- 顶部外部页面工具栏 -->
    <div
      class="flex shrink-0 flex-wrap items-center justify-between gap-2 rounded-xl border border-border/80 bg-card px-3 py-2 shadow-[0_1px_2px_0_oklch(0.18_0.015_255/0.04)] dark:shadow-none"
    >
      <div class="flex min-w-0 flex-1 items-center gap-2">
        <Button variant="ghost" size="sm" class="shrink-0 text-muted-foreground" @click="goBack">
          <ArrowLeft class="size-3.5" />
          返回
        </Button>
        <Separator orientation="vertical" class="h-4" />
        <Globe class="size-3.5 shrink-0 text-muted-foreground" />
        <span
          class="truncate font-mono text-xs text-muted-foreground"
          :title="rawUrl || '未指定页面地址'"
        >
          {{ rawUrl || '未指定页面地址' }}
        </span>
      </div>

      <div class="flex shrink-0 items-center gap-1.5">
        <Button variant="outline" size="sm" :disabled="!url" @click="retry">
          <RefreshCw class="size-3.5" :class="iframeLoading && 'animate-spin'" />
          刷新
        </Button>
        <Button v-if="safeExternalUrl" variant="outline" size="sm" as-child>
          <a :href="safeExternalUrl" target="_blank" rel="noopener noreferrer">
            <ExternalLink class="size-3.5" />
            新窗口打开
          </a>
        </Button>
      </div>
    </div>

    <!-- 内嵌内容容器 -->
    <div
      class="relative flex min-h-0 flex-1 overflow-hidden rounded-xl border border-border/80 bg-card shadow-[0_1px_2px_0_oklch(0.18_0.015_255/0.04)] dark:shadow-none"
    >
      <template v-if="url">
        <div
          v-if="iframeLoading"
          class="pointer-events-none absolute inset-0 z-10 flex items-center justify-center bg-card/80 backdrop-blur-xs"
        >
          <div class="flex items-center gap-2 text-xs text-muted-foreground">
            <Loader2 class="size-4 animate-spin text-primary" />
            正在加载外部页面…
          </div>
        </div>
        <iframe
          :key="$route.fullPath"
          :src="url"
          title="外部页面"
          class="block size-full border-0"
          referrerpolicy="no-referrer"
          sandbox="allow-scripts allow-same-origin allow-forms allow-popups allow-downloads"
          @load="iframeLoading = false"
        ></iframe>
      </template>

      <div v-else class="flex flex-1 items-center justify-center">
        <EmptyState
          :title="rawUrl && !allowed ? '无法嵌入该页面' : '无法加载外部页面'"
          :description="
            rawUrl && !allowed
              ? '该地址不在允许嵌入的白名单中，请联系管理员配置 VITE_IFRAME_ALLOWED_ORIGINS。'
              : '未提供有效的外部链接地址，请返回后重新选择菜单项。'
          "
        >
          <template #icon>
            <Globe class="size-5" />
          </template>
          <template #action>
            <Button variant="outline" size="sm" @click="goBack">
              <ArrowLeft class="size-3.5" />
              返回上一页
            </Button>
          </template>
        </EmptyState>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { ArrowLeft, ExternalLink, Globe, Loader2, RefreshCw } from '@lucide/vue';
import { Button } from '@/components/ui/button';
import { Separator } from '@/components/ui/separator';
import EmptyState from '@/components/common/EmptyState.vue';
import { isAllowedIframeUrl } from '@/utils/iframe';

const route = useRoute();
const router = useRouter();
const iframeLoading = ref(true);

const rawUrl = computed(() => (route.query.url as string) || '');
const allowed = computed(() => isAllowedIframeUrl(rawUrl.value));

const safeExternalUrl = computed(() => {
  if (!allowed.value) return '';
  try {
    const u = new URL(rawUrl.value);
    if (u.protocol !== 'http:' && u.protocol !== 'https:') return '';
    return u.toString();
  } catch {
    return '';
  }
});

/* 1️⃣ 用计算属性，每次点击都会带新的 _t，使 iframe 重新加载 */
const url = computed(() => {
  if (!safeExternalUrl.value) return '';
  try {
    const u = new URL(safeExternalUrl.value); // 避免污染原始 url
    u.searchParams.set('_t', (route.query._t as string) || Date.now().toString());
    return u.toString();
  } catch {
    return '';
  }
});

watch(
  () => route.fullPath,
  () => {
    iframeLoading.value = Boolean(url.value);
  },
  { immediate: true }
);

/* 2️⃣ 重试：改一次 query 里的 _t 即可 */
const retry = () => {
  iframeLoading.value = true;
  router.replace({
    name: route.name!,
    query: { ...route.query, _t: Date.now() },
  });
};

const goBack = () => {
  router.go(-1);
};
</script>
