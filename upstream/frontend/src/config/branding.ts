/**
 * branding.ts — 品牌配置中心（T-BRAND-01，REQ-23）
 * 所有页面标题、登录页、导航、关于页必须引用本配置，禁止硬编码品牌文案。
 * Logo 源图：根目录 branding/logo-source.png（选定资产，衍生图标由管线生成）。
 */
export const PRODUCT_NAME = 'LingGenAI';
export const PRODUCT_FULL_NAME = 'LingGenAI-enterprise-kb';

export interface EditionBranding {
  /** LITE 轻量版 / ENT 算力盒子版 */
  edition: 'LITE' | 'ENT';
  displayName: string;
}

export const EDITIONS: Record<'LITE' | 'ENT', EditionBranding> = {
  LITE: { edition: 'LITE', displayName: `${PRODUCT_NAME} LITE` },
  ENT: { edition: 'ENT', displayName: `${PRODUCT_NAME} ENT` },
};

export const branding = {
  productName: PRODUCT_NAME,
  productFullName: PRODUCT_FULL_NAME,
  /** 登录页/导航 logo（衍生自 branding/logo-source.png） */
  logoUrl: '/branding/logo.png',
  /** 浏览器 favicon */
  faviconUrl: '/branding/favicon-32.png',
  /** 主品牌色（logo 主蓝提取，待资产管线标定） */
  primaryColor: '#1668dc',
  /** 页面 title 统一格式 */
  pageTitle: (page?: string) => (page ? `${page} · ${PRODUCT_NAME}` : PRODUCT_NAME),
  /** 关于/许可页：上游版权致谢（REQ-23.5，唯一允许出现上游品牌名的位置） */
  upstreamNotice: {
    name: 'LingGenAI',
    url: 'https://github.com/Tencent/WeKnora',
    license: 'MIT',
    noticePath: '/LICENSES/LingGenAI-THIRD_PARTY_NOTICES.md',
  },
} as const;

export type Branding = typeof branding;
