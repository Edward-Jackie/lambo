import type { UserInfo } from '@vben/types';

import { isAxiosError } from '@vben/request';

import { requestClient } from '#/api/request';

export function isEditConflict(error: unknown) {
  return (
    isAxiosError<{ data?: { field?: string } }>(error) &&
    error.response?.status === 409 &&
    error.response.data?.data?.field === 'version'
  );
}

// 用户管理与个人资料共用字段错误，其他错误由请求客户端统一提示。
export function getAccountFieldError(error: unknown) {
  if (!isAxiosError<{ data?: { field?: string }; message?: string }>(error))
    return;
  const result = error.response?.data;
  const field = result?.data?.field;
  if ((field === 'username' || field === 'realName') && result?.message) {
    return { field, message: result.message } as const;
  }
}

/**
 * 获取用户信息
 */
export async function getUserInfoApi() {
  return requestClient.get<ProfileFields & UserInfo>('/api/user/info');
}

export interface ProfileFields {
  version: number;
  realName: string;
  email: string;
  avatar: string;
  introduction: string;
}
export function saveProfileApi(data: ProfileFields) {
  return requestClient.put('/api/user/profile', data);
}
export function changePasswordApi(oldPassword: string, newPassword: string) {
  return requestClient.put('/api/user/password', { oldPassword, newPassword });
}
