// 外部页面嵌入白名单。
//
// 安全背景：/external-iframe 的 URL 来自查询参数，若不限制，任何站点都能在
// 受信任的管理界面内加载（钓鱼、点击劫持、凭据泄露风险）。
// 只有显式配置 VITE_IFRAME_ALLOWED_ORIGINS 中的来源才允许嵌入，默认全部拒绝。
//
// 配置方式（构建时）：VITE_IFRAME_ALLOWED_ORIGINS="https://wiki.example.com,https://grafana.example.com"

const allowedOrigins: string[] = (import.meta.env.VITE_IFRAME_ALLOWED_ORIGINS || '')
  .split(',')
  .map((s) => s.trim())
  .filter(Boolean)
  .map((s) => {
    try {
      return new URL(s).origin;
    } catch {
      return '';
    }
  })
  .filter(Boolean);

export function getAllowedIframeOrigins(): string[] {
  return allowedOrigins;
}

// isAllowedIframeUrl 判断目标 URL 是否在白名单内。
// 仅比较 scheme + host + port，忽略路径与查询参数。
export function isAllowedIframeUrl(raw: string): boolean {
  if (!raw) return false;
  try {
    const url = new URL(raw, window.location.origin);
    // 只允许 http/https，避免 javascript:、data: 等危险协议。
    if (url.protocol !== 'http:' && url.protocol !== 'https:') {
      return false;
    }
    return allowedOrigins.includes(url.origin);
  } catch {
    return false;
  }
}
