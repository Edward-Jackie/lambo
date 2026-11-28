// 由 Lambo 生成，仅登记组件路径与路由名称，不参与实际路由。
// Vben 以 accessMode: 'backend' 运行，侧边栏与路由完全来自 /api/menu/all 返回的数据库菜单；
// 调整菜单请改「系统管理 → 菜单管理」或 backend/internal/business/seed/leave_request.sql。
import type { RouteRecordRaw } from 'vue-router';

const routes: RouteRecordRaw[] = [
  {
    name: 'BusinessLeaveRequest',
    path: '/business/leave-request',
    component: () => import('#/views/business/leave-request/index.vue'),
    meta: { title: '部门申请审批', icon: 'lucide:file-check', keepAlive: true },
  },
];

export default routes;
