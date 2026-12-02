<script setup lang="ts">
import type { Job, JobSpec, JobRun } from '#/api/business/job';
import { onMounted, reactive, ref } from 'vue';
import { Page } from '@vben/common-ui';
import { Plus } from '@vben/icons';
import {
  ElButton,
  ElDialog,
  ElForm,
  ElFormItem,
  ElInput,
  ElMessage,
  ElMessageBox,
  ElOption,
  ElPagination,
  ElSelect,
  ElTable,
  ElTableColumn,
  ElTag,
} from 'element-plus';
import { useBusinessGrid } from '#/adapter/vxe-table';
import { jobsApi } from '#/api/business/job';

defineOptions({ name: 'BusinessJob' });
const tasks = ref<Record<string, string>>({});
async function loadTasks() {
  tasks.value = await jobsApi.tasks();
}
onMounted(loadTasks);
const permissions = {
  create: 'system:job:create',
  update: 'system:job:update',
  remove: 'system:job:delete',
  run: 'system:job:run',
};
function date(ms: number) {
  return ms
    ? new Date(ms).toLocaleString('zh-CN', {
        timeZone: 'Asia/Shanghai',
        hour12: false,
      })
    : '—';
}
const [Grid, gridApi] = useBusinessGrid<Job>({
  formOptions: {
    schema: [
      {
        fieldName: 'name',
        label: '任务名称',
        component: 'Input',
        componentProps: { clearable: true },
      },
      {
        fieldName: 'enabled',
        label: '状态',
        component: 'Select',
        componentProps: {
          clearable: true,
          options: [
            { label: '已启用', value: 'true' },
            { label: '已暂停', value: 'false' },
          ],
        },
      },
    ],
    submitOnEnter: true,
  },
  gridOptions: {
    height: 'auto',
    pagerConfig: { pageSize: 20 },
    rowConfig: { keyField: 'id' },
    columns: [
      { field: 'name', title: '任务名称', minWidth: 150 },
      {
        field: 'task',
        title: '处理器',
        minWidth: 150,
        slots: { default: 'task' },
      },
      { field: 'schedule', title: 'Cron 表达式', minWidth: 135 },
      {
        field: 'enabled',
        title: '状态',
        width: 95,
        slots: { default: 'status' },
      },
      {
        field: 'nextRun',
        title: '下次执行（上海）',
        minWidth: 175,
        formatter: ({ cellValue }: { cellValue: number }) => date(cellValue * 1000),
      },
      { title: '操作', minWidth: 290, slots: { default: 'actions' } },
    ],
    proxyConfig: {
      ajax: {
        query: (
          { page }: { page: { currentPage: number; pageSize: number } },
          values: { name?: string; enabled?: string } = {},
        ) =>
          jobsApi.list({
            page: page.currentPage,
            pageSize: page.pageSize,
            name: values.name || undefined,
            enabled: values.enabled ? values.enabled === 'true' : undefined,
          }),
      },
    },
  },
});
const editing = ref(false),
  editId = ref<number>(),
  saving = ref(false);
const form = reactive<JobSpec>({ name: '', task: '', schedule: '' });
async function edit(row?: Job) {
  if (!Object.keys(tasks.value).length) await loadTasks();
  editId.value = row?.id;
  Object.assign(form, {
    name: row?.name ?? '',
    task: row?.task ?? Object.keys(tasks.value)[0] ?? '',
    schedule: row?.schedule ?? '0 2 * * *',
  });
  editing.value = true;
}
async function save() {
  if (saving.value) return;
  if (!form.name.trim() || !form.task || !form.schedule.trim()) {
    ElMessage.warning('请填写任务名称、处理器和 Cron 表达式');
    return;
  }
  saving.value = true;
  try {
    await jobsApi.save({ ...form }, editId.value);
    editing.value = false;
    ElMessage.success(editId.value ? '任务已保存' : '任务已创建，当前已暂停');
    await gridApi.query();
  } finally {
    saving.value = false;
  }
}
const pending = ref(new Set<number>());
async function action(row: Job, kind: 'enable' | 'run' | 'remove') {
  if (pending.value.has(row.id)) return;
  pending.value.add(row.id);
  try {
    if (kind === 'enable') {
      await jobsApi.enable(row);
      ElMessage.success(row.enabled ? '任务已暂停' : '任务已启用');
    } else {
      const removing = kind === 'remove';
      try {
        await ElMessageBox.confirm(
          removing
            ? '删除后保留已有执行记录。'
            : `立即执行「${row.name}」一次？`,
          removing ? '确认删除任务' : '确认执行',
          {
            type: removing ? 'warning' : 'info',
            confirmButtonText: removing ? '删除' : '执行',
            cancelButtonText: '取消',
          },
        );
      } catch {
        return;
      }
      if (removing) {
        await jobsApi.remove(row.id);
        ElMessage.success('任务已删除');
      } else {
        const run = await jobsApi.run(row.id);
        if (run.success) ElMessage.success(run.message);
        else ElMessage.error(run.message);
      }
    }
    await gridApi.query();
  } finally {
    pending.value.delete(row.id);
  }
}
const logsOpen = ref(false),
  logsBusy = ref(false),
  logPage = ref(1),
  total = ref(0);
const logJob = ref<Job>(),
  runs = ref<JobRun[]>([]);
let requestNumber = 0;
async function getRuns(page: number) {
  const current = ++requestNumber;
  logPage.value = page;
  logsBusy.value = true;
  runs.value = [];
  try {
    const result = await jobsApi.runs({
      page,
      pageSize: 10,
      jobId: logJob.value?.id,
    });
    if (current === requestNumber) {
      runs.value = result.items;
      total.value = result.total;
    }
  } finally {
    if (current === requestNumber) logsBusy.value = false;
  }
}
async function logs(row?: Job) {
  logJob.value = row;
  total.value = 0;
  logsOpen.value = true;
  await getRuns(1);
}
</script>
<template>
  <Page auto-content-height>
    <Grid table-title="定时任务">
      <template #toolbar-tools
        ><ElButton @click="logs()">执行记录</ElButton
        ><ElButton
          v-access:code="[permissions.create]"
          type="primary"
          @click="edit()"
          ><Plus class="mr-1 size-4" />新增</ElButton
        ></template
      >
      <template #task="{ row }">{{ tasks[row.task] || row.task }}</template>
      <template #status="{ row }"
        ><ElTag :type="row.enabled ? 'success' : 'info'">{{
          row.enabled ? '已启用' : '已暂停'
        }}</ElTag></template
      >
      <template #actions="{ row }">
        <ElButton
          v-access:code="[permissions.update]"
          link
          type="primary"
          @click="edit(row)"
          >编辑</ElButton
        >
        <ElButton
          v-access:code="[permissions.update]"
          link
          type="primary"
          :disabled="pending.has(row.id)"
          @click="action(row, 'enable')"
          >{{ row.enabled ? '暂停' : '启用' }}</ElButton
        >
        <ElButton
          v-access:code="[permissions.run]"
          link
          type="primary"
          :disabled="pending.has(row.id)"
          @click="action(row, 'run')"
          >立即执行</ElButton
        >
        <ElButton link type="primary" @click="logs(row)">记录</ElButton>
        <ElButton
          v-access:code="[permissions.remove]"
          link
          type="danger"
          :disabled="pending.has(row.id)"
          @click="action(row, 'remove')"
          >删除</ElButton
        >
      </template></Grid
    >
    <ElDialog
      v-model="editing"
      :title="editId ? '编辑任务' : '新增任务'"
      width="min(500px, 94vw)"
    >
      <ElForm label-position="top" @submit.prevent="save">
        <ElFormItem label="任务名称" required
          ><ElInput v-model="form.name" maxlength="64"
        /></ElFormItem>
        <ElFormItem label="处理器" required
          ><ElSelect v-model="form.task"
            ><ElOption
              v-for="(label, key) in tasks"
              :key="key"
              :value="key"
              :label="label" /></ElSelect
        ></ElFormItem>
        <ElFormItem label="Cron 表达式（上海时区）" required
          ><ElInput
            v-model="form.schedule"
            maxlength="96"
            placeholder="分 时 日 月 周"
          /><span class="text-sm text-muted-foreground"
            >例如 0 2 * * * 表示每天凌晨 2 点执行。</span
          ></ElFormItem
        > </ElForm
      ><template #footer
        ><ElButton @click="editing = false">取消</ElButton
        ><ElButton type="primary" :loading="saving" @click="save"
          >保存</ElButton
        ></template
      ></ElDialog
    >
    <ElDialog
      v-model="logsOpen"
      :title="logJob ? logJob.name + ' · 执行记录' : '全部执行记录'"
      width="min(960px, 96vw)"
    >
      <ElTable v-loading="logsBusy" :data="runs" empty-text="暂无执行记录">
        <ElTableColumn prop="name" label="任务名称" min-width="120" />
        <ElTableColumn label="开始时间（上海）" min-width="176"
          ><template #default="{ row }">{{
            date(row.startedAt)
          }}</template></ElTableColumn
        >
        <ElTableColumn label="触发方式" min-width="120"
          ><template #default="{ row }">{{
            row.source === 'manual' ? '手动 · #' + row.actorId : '定时'
          }}</template></ElTableColumn
        >
        <ElTableColumn label="耗时" width="88"
          ><template #default="{ row }"
            >{{ row.finishedAt - row.startedAt }} ms</template
          ></ElTableColumn
        >
        <ElTableColumn label="结果" width="80"
          ><template #default="{ row }"
            ><ElTag :type="row.success ? 'success' : 'danger'">{{
              row.success ? '成功' : '失败'
            }}</ElTag></template
          ></ElTableColumn
        >
        <ElTableColumn prop="message" label="说明" min-width="160" /> </ElTable
      ><ElPagination
        class="mt-3"
        :current-page="logPage"
        :page-size="10"
        :total="total"
        layout="prev, pager, next, total"
        @current-change="getRuns"
    /></ElDialog>
  </Page>
</template>
