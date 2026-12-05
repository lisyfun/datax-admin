<template>
  <div
    class="relative flex min-h-[100dvh] flex-col items-center justify-center overflow-hidden bg-surface-canvas px-6 py-12"
  >
    <div
      class="pointer-events-none absolute inset-0 opacity-[0.45] dark:opacity-[0.22]"
      style="
        background-image:
          linear-gradient(to right, var(--border) 1px, transparent 1px),
          linear-gradient(to bottom, var(--border) 1px, transparent 1px);
        background-size: 40px 40px;
        mask-image: radial-gradient(ellipse 60% 55% at 50% 45%, black 10%, transparent 75%);
      "
    />

    <div
      class="relative w-full max-w-md rounded-2xl border border-border/80 bg-card p-8 text-center shadow-[0_1px_2px_0_oklch(0.18_0.015_255/0.04)] dark:shadow-none"
    >
      <div class="mx-auto mb-5 flex size-12 items-center justify-center rounded-xl border border-border/80 bg-muted/60 text-muted-foreground">
        <Compass class="size-6" />
      </div>

      <Badge variant="neutral" class="font-mono">HTTP 404</Badge>

      <div class="mt-3 text-6xl leading-none font-semibold tracking-tight text-foreground tabular-nums">
        404
      </div>

      <h1 class="mt-4 text-lg font-semibold tracking-tight text-foreground">页面未找到</h1>
      <p class="mt-2 text-[13px] leading-relaxed text-muted-foreground">
        抱歉，你访问的页面不存在或已被移除。请检查访问地址，或返回控制台首页继续操作。
      </p>

      <div v-if="currentPath" class="mt-4 flex justify-center">
        <span class="code-inline max-w-full truncate" :title="currentPath">
          {{ currentPath }}
        </span>
      </div>

      <div class="mt-7 flex items-center justify-center gap-2.5">
        <Button variant="outline" @click="goBack">
          <ArrowLeft class="size-4" />
          返回上一页
        </Button>
        <Button @click="goHome">
          返回首页
          <ArrowRight class="size-4" />
        </Button>
      </div>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ArrowLeft, ArrowRight, Compass } from '@lucide/vue'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'

const route = useRoute()
const router = useRouter()

const currentPath = computed(() => route.fullPath || '')

function goHome() {
  router.push('/')
}

function goBack() {
  router.back()
}
</script>
