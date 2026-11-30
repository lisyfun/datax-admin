<template>
  <div class="external-iframe-container">
    <div v-if="!allowed" class="iframe-error">
      <h3>无法嵌入该页面</h3>
      <p>该地址不在允许嵌入的白名单中，请联系管理员配置 VITE_IFRAME_ALLOWED_ORIGINS。</p>
    </div>
    <div v-else class="iframe-wrapper">
      <iframe
        :key="$route.fullPath"
        :src="url"
        class="external-iframe"
        referrerpolicy="no-referrer"
        sandbox="allow-scripts allow-same-origin allow-forms allow-popups allow-downloads"
      ></iframe>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import { useRoute } from 'vue-router';
import { isAllowedIframeUrl } from '@/utils/iframe';

const route = useRoute();

// 只允许白名单内的来源被嵌入，防止任意站点在受信管理界面中加载。
const rawUrl = computed(() => (route.query.url as string) || '');
const allowed = computed(() => isAllowedIframeUrl(rawUrl.value));

/* 每次点击都会带新的 _t，使 iframe 重新加载 */
const url = computed(() => {
  if (!allowed.value) return '';
  const u = new URL(rawUrl.value);
  u.searchParams.set('_t', (route.query._t as string) || Date.now().toString());
  return u.toString();
});
</script>

<style scoped>
.external-iframe-container {
  height: 100vh;
  display: flex;
  flex-direction: column;
  background: var(--color-bg-1);
}

.iframe-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px 24px;
  border-bottom: 1px solid var(--color-border-2);
  background: var(--color-bg-1);
}

.iframe-header h3 {
  margin: 0;
  color: var(--color-text-1);
  font-weight: 600;
}

.iframe-wrapper {
  flex: 1;
  position: relative;
  overflow: hidden;
}

.external-iframe {
  width: 100%;
  height: 100%;
  border: none;
  display: block;
}

.iframe-loading,
.iframe-error {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  text-align: center;
}

.iframe-loading p {
  margin-top: 16px;
  color: var(--color-text-2);
}

.iframe-error {
  width: 100%;
  max-width: 480px;
  padding: 24px;
  color: var(--color-text-2);
}

/* 响应式设计 */
@media (max-width: 768px) {
  .iframe-header {
    padding: 12px 16px;
  }

  .iframe-header h3 {
    font-size: 16px;
  }
}
</style>
