import type { FormValues } from '@vben/common-ui';
import type { VxeTableGridOptions } from '@vben/plugins/vxe-table';

import type { ComponentPropsMap, ComponentType } from './component';

import { computed, h, watch } from 'vue';

import {
  setupVbenVxeTable,
  useVbenVxeGrid as useGrid,
} from '@vben/plugins/vxe-table';

import { breakpointsTailwind, useBreakpoints } from '@vueuse/core';
import { ElButton, ElImage } from 'element-plus';

import { useVbenForm } from './form';

setupVbenVxeTable({
  configVxeTable: (vxeUI) => {
    vxeUI.setConfig({
      grid: {
        align: 'center',
        border: false,
        columnConfig: {
          resizable: true,
        },
        minHeight: 180,
        formConfig: {
          // 全局禁用vxe-table的表单配置，使用formOptions
          enabled: false,
        },
        proxyConfig: {
          autoLoad: true,
          response: {
            result: 'items',
            total: 'total',
            list: 'items',
          },
          showActiveMsg: true,
          showResponseMsg: false,
        },
        round: true,
        showOverflow: true,
        size: 'small',
      } as VxeTableGridOptions,
    });

    // 表格配置项可以用 cellRender: { name: 'CellImage' },
    vxeUI.renderer.add('CellImage', {
      renderTableDefault(renderOpts, params) {
        const { props } = renderOpts;
        const { column, row } = params;
        const src = row[column.field];
        return h(ElImage, { src, previewSrcList: [src], ...props });
      },
    });

    // 表格配置项可以用 cellRender: { name: 'CellLink' },
    vxeUI.renderer.add('CellLink', {
      renderTableDefault(renderOpts) {
        const { props } = renderOpts;
        return h(
          ElButton,
          { size: 'small', link: true },
          { default: () => props?.text },
        );
      },
    });

    // 这里可以自行扩展 vxe-table 的全局配置，比如自定义格式化
    // vxeUI.formats.add
  },
  useVbenForm,
});

export const useVbenVxeGrid = <
  T extends Record<string, any>,
  TFormValues extends FormValues = FormValues,
  TSubmitValues extends FormValues = TFormValues,
>(
  ...rest: Parameters<
    typeof useGrid<
      T,
      ComponentType,
      ComponentPropsMap,
      TFormValues,
      TSubmitValues
    >
  >
) =>
  useGrid<T, ComponentType, ComponentPropsMap, TFormValues, TSubmitValues>(
    ...rest,
  );

// 标题和主操作位于首行，基础筛选保持可见，更多条件由 Vben 表单展开。
export function useBusinessGrid<
  T extends Record<string, any>,
  TFormValues extends FormValues = FormValues,
  TSubmitValues extends FormValues = TFormValues,
>(
  options: Parameters<
    typeof useVbenVxeGrid<T, TFormValues, TSubmitValues>
  >[0],
) {
  const { formOptions, gridOptions } = options;
  const desktop = useBreakpoints(breakpointsTailwind).greaterOrEqual('lg');
  // 桌面三列，最后一列留给查询和重置；窄屏首行保留一个条件。
  const canExpand = computed(() => (formOptions?.schema?.length ?? 0) > (desktop.value ? 2 : 1));
  const result = useVbenVxeGrid<T, TFormValues, TSubmitValues>({
    gridClass: '[&_.vxe-table--empty-content]:text-muted-foreground',
    separator: false,
    showSearchForm: true,
    ...options,
    formOptions: formOptions && {
      collapsed: true,
      collapsedRows: 1,
      showCollapseButton: canExpand.value,
      ...formOptions,
    },
    gridOptions: {
      layouts: [['Toolbar', 'Form'], ['Top', 'Table', 'Bottom', 'Pager']],
      ...gridOptions,
      toolbarConfig: {
        custom: true,
        refresh: true,
        search: !!formOptions,
        zoom: true,
        ...gridOptions?.toolbarConfig,
      },
    },
  });
  if (formOptions && formOptions.showCollapseButton === undefined) {
    const [, gridApi] = result;
    watch(canExpand, (showCollapseButton) => {
      gridApi.setState({ formOptions: { showCollapseButton } });
    });
  }
  return result;
}

export type * from '@vben/plugins/vxe-table';
