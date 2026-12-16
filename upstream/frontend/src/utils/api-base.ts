export function getApiBaseUrl(): string {
  // T-DESK-02：连接算力盒子模式优先（登录页配置后写入 localStorage.lgk_box_url 并 reload）。
  try {
    const boxUrl = localStorage.getItem('lgk_box_url');
    if (boxUrl && /^https?:\/\//.test(boxUrl)) {
      return boxUrl.replace(/\/+$/, '');
    }
  } catch {
    // SSR/无 localStorage 环境回退默认
  }
  // LocalHub plugin patch (2026-04-29): respect vite's BASE_URL so that
  // axios calls work at `/app/weknora/` (LocalHub reverse proxy). Without
  // this · axios hits `/api/v1/...` at LocalHub root · gets 404 "Cannot
  // POST". Strip trailing slash so axios doesn't produce `/app/weknora//api/v1/...`.
  // See: plugins/weknora/patches/api-base-baseurl.patch
  const base = (import.meta.env?.BASE_URL || '/').replace(/\/+$/, '');
  return base;
}
