import type { UserInfo } from '@vben/types';

import { requestClient } from '#/api/request';

/**
 * 获取用户信息
 */
export async function getUserInfoApi() {
  return requestClient.get<UserInfo & ProfileFields>('/api/user/info');
}

export interface ProfileFields {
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
