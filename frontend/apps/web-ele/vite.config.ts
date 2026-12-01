import { defineConfig, viteCssLayerPlugin } from '@vben/vite-config';

import lucide from '@iconify/json/json/lucide.json' with { type: 'json' };
import ElementPlus from 'unplugin-element-plus/vite';

// IAM 内置菜单与权限树的回退图标在构建时提取，浏览器只收到这些条目。
const menuIconNames = [
  'briefcase',
  'briefcase-business',
  'file-text',
  'folder',
  'key-round',
  'menu',
  'network',
  'scan',
  'settings',
  'shield',
  'users',
  'wrench',
] as const;
const menuIcons = {
  prefix: lucide.prefix,
  width: lucide.width,
  height: lucide.height,
  icons: Object.fromEntries(
    menuIconNames.map((name) => [name, lucide.icons[name]]),
  ),
};

export default defineConfig(async () => {
  return {
    application: {},
    vite: {
      define: { __LAMBO_MENU_ICONS__: JSON.stringify(menuIcons) },
      plugins: [
        // element-plus 的 css 包进 @layer el，使 Tailwind 工具类可覆盖组件样式
        viteCssLayerPlugin({ layerName: 'el', packageName: 'element-plus' }),
        ElementPlus({ format: 'esm' }),
      ],
      server: {
        proxy: {
          '/api': {
            changeOrigin: true,
            // 保留完整 API 路径，登录和生成的业务接口共用同一真实后端。
            target: 'http://127.0.0.1:8000',
            ws: true,
          },
        },
      },
    },
  };
});
