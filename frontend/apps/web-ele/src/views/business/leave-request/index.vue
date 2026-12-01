<script lang="ts" setup>
import type { LeaveRequestApi } from '#/api/business/leave-request';

import { computed, ref } from 'vue';

import { Page, useVbenModal } from '@vben/common-ui';
import { Plus } from '@vben/icons';
import { useUserStore } from '@vben/stores';

import { ElButton, ElMessage, ElMessageBox, ElTag } from 'element-plus';

import { useBusinessGrid } from '#/adapter/vxe-table';
import {
  getLeaveRequestList,
  runLeaveRequestAction,
} from '#/api/business/leave-request';

import {
  actionAvailability,
  actionLabels,
  actionNames,
  actionPermissions,
  columns,
  editableStatuses,
  getSearchSchema,
  title,
} from './data';
import { leaveRequestStatusLabel, leaveRequestStatusTone } from './dict';
import RecordForm from './form.vue';

defineOptions({ name: 'BusinessLeaveRequest' });

type TagType = 'danger' | 'info' | 'primary' | 'success' | 'warning';

function tagType(status: string): TagType {
  const tone = leaveRequestStatusTone(status);
  return (
    ['info', 'success', 'warning', 'danger', 'primary'].includes(tone)
      ? tone
      : 'info'
  ) as TagType;
}

const userStore = useUserStore();
const currentUserID = computed(() => Number(userStore.userInfo?.userId ?? 0));
const stats = ref<LeaveRequestApi.Stats>({ pending: 0, mine: 0, draft: 0 });
const acting = ref(new Set<string>());
const [Modal, modalApi] = useVbenModal({ connectedComponent: RecordForm });
// 快速切换筛选条件时，只有最后一次请求可以覆盖待办统计，避免旧响应回写。
let querySequence = 0;

const [Grid, gridApi] = useBusinessGrid<LeaveRequestApi.Row>({
  formOptions: {
    schema: getSearchSchema(),
    submitOnChange: false,
    submitOnEnter: true,
  },
  gridOptions: {
    columns,
    height: 'auto',
    pagerConfig: { pageSize: 20 },
    rowConfig: { keyField: 'id' },
    proxyConfig: {
      ajax: {
        query: async (
          { page }: { page: { currentPage: number; pageSize: number } },
          values: Partial<LeaveRequestApi.Query> = {},
        ) => {
          const sequence = ++querySequence;
          const result = await getLeaveRequestList({
            page: page.currentPage,
            pageSize: page.pageSize,
            title: values.title === '' ? undefined : values.title ?? undefined,
            status: values.status ?? undefined,
            mine: values.mine ?? undefined,
          });
          if (sequence === querySequence) stats.value = result.stats;
          return result;
        },
      },
    },
  },
});

// 按钮只做可见性判断：非法状态、自审、跨部门、重复处理与版本冲突均由后端拒绝。
function canAct(row: LeaveRequestApi.Row, action: LeaveRequestApi.ActionName) {
  if (!actionAvailability[action].includes(row.status)) return false;
  if (
    (action === 'approve' || action === 'reject') &&
    currentUserID.value !== 0 &&
    row.applicantId === currentUserID.value
  ) {
    return false;
  }
  return true;
}

function openForm(
  mode: 'create' | 'detail' | 'edit',
  row?: LeaveRequestApi.Row,
) {
  modalApi.setData({ mode, id: row?.id }).open();
}

async function onAction(
  row: LeaveRequestApi.Row,
  action: LeaveRequestApi.ActionName,
) {
  const key = `${row.id}:${action}`;
  if (acting.value.has(key)) return;
  let comment: undefined | string;
  if (action === 'reject') {
    try {
      const { value } = await ElMessageBox.prompt(
        '请填写驳回意见，提交后申请回到已驳回状态，可修改后重新提交。',
        '驳回申请',
        {
          confirmButtonText: '驳回',
          cancelButtonText: '取消',
          inputType: 'textarea',
          inputValidator: (input: string) =>
            input && input.trim() ? true : '驳回意见不能为空',
        },
      );
      comment = String(value).trim();
    } catch {
      return;
    }
  } else {
    try {
      await ElMessageBox.confirm(
        `确定${actionLabels[action]}这条申请吗？后端会重新校验状态与数据范围。`,
        '确认操作',
        { confirmButtonText: actionLabels[action], cancelButtonText: '取消', type: 'warning' },
      );
    } catch {
      return;
    }
  }
  acting.value.add(key);
  try {
    await runLeaveRequestAction(row.id, action, {
      version: row.version,
      ...(comment ? { comment } : {}),
    });
    ElMessage.success(`${actionLabels[action]}成功`);
    // 一次刷新同时更新列表、详情数据、待办统计与按钮状态。
    await gridApi.reload();
  } catch {
    // 接口错误（含 403/409）由统一请求客户端显示；冲突时建议用户刷新列表。
  } finally {
    acting.value.delete(key);
  }
}
</script>

<template>
  <Page auto-content-height>
    <Modal @success="gridApi.query()" />
    <Grid :table-title="title">
      <template #toolbar-actions>
        <div class="ml-3 flex flex-wrap items-center gap-x-4 text-sm text-muted-foreground">
          <span>待审核：<b>{{ stats.pending }}</b></span>
          <span>我提交的：<b>{{ stats.mine }}</b></span>
          <span>草稿：<b>{{ stats.draft }}</b></span>
        </div>
      </template>
      <template #toolbar-tools>
        <ElButton v-access:code="['leave:request:create']" type="primary" @click="openForm('create')">
          <Plus class="mr-1 size-4" />新增申请
        </ElButton>
      </template>
      <template #statusCell="{ row }">
        <ElTag :type="tagType(row.status)">
          {{ leaveRequestStatusLabel(row.status) }}
        </ElTag>
      </template>
      <template #actions="{ row }">
        <ElButton v-access:code="['leave:request:query']" link type="primary" @click="openForm('detail', row)">
          详情
        </ElButton>
        <ElButton
          v-if="editableStatuses.includes(row.status)"
          v-access:code="['leave:request:update']"
          link
          type="primary"
          @click="openForm('edit', row)"
        >
          编辑
        </ElButton>
        <template v-for="action in actionNames" :key="action">
          <ElButton
            v-if="canAct(row, action)"
            v-access:code="[actionPermissions[action]]"
            link
            :type="action === 'reject' || action === 'withdraw' ? 'danger' : 'primary'"
            :loading="acting.has(`${row.id}:${action}`)"
            @click="onAction(row, action)"
          >
            {{ actionLabels[action] }}
          </ElButton>
        </template>
      </template>
    </Grid>
  </Page>
</template>
