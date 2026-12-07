<template>
  <div
    class="app-shell-backdrop relative flex min-h-[100dvh] flex-col items-center justify-center overflow-hidden px-6 py-12"
  >
    <div
      class="relative w-full max-w-md rounded-none border-2 border-border-strong bg-card p-8 text-center shadow-lg"
    >
      <div class="mx-auto mb-5 flex size-12 items-center justify-center rounded-none border border-border-strong bg-surface-subtle text-foreground shadow-xs">
        <Compass class="size-6" />
      </div>

      <Badge variant="danger" class="font-mono">ERR // HTTP 404</Badge>

      <div class="mt-3 font-mono text-7xl leading-none font-bold tracking-[-0.04em] text-foreground tabular-nums">
        404
      </div>

      <h1 class="mt-4 text-lg font-bold tracking-[0.04em] uppercase text-foreground">页面未找到 / ROUTE NOT FOUND</h1>
      <p class="mt-2 font-mono text-[12px] leading-relaxed text-muted-foreground">
        目标路径不存在或已被移除。请核对访问地址，或返回控制台首页继续操作。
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
