import { defineStore } from 'pinia';
import * as userApi from '@/api/user';
import { ref } from 'vue';
import type { UserInfo } from '@/types/user';

export const useUserStore = defineStore('user', () => {
  const userInfo = ref<UserInfo | null>(null);
  let pendingUserInfoPromise: Promise<UserInfo | null> | null = null;

  async function login(username: string, password: string) {
    await userApi.login({ username, password });
    await getUserInfo();
  }

  async function register(username: string, password: string, nickname?: string, email?: string) {
    await userApi.register({ username, password, nickname, email });
  }

  async function getUserInfo(): Promise<UserInfo | null> {
    if (pendingUserInfoPromise) {
      return pendingUserInfoPromise;
    }
    pendingUserInfoPromise = (async () => {
      const res = await userApi.getUserInfo();
      userInfo.value = res.data;
      return userInfo.value;
    })();
    try {
      return await pendingUserInfoPromise;
    } finally {
      pendingUserInfoPromise = null;
    }
  }

  async function ensureUserInfo(force = false): Promise<UserInfo | null> {
    if (!force && userInfo.value) {
      return userInfo.value;
    }
    return getUserInfo();
  }

  async function updatePassword(oldPassword: string, newPassword: string) {
    await userApi.updatePassword({ oldPassword, newPassword });
  }

  async function updateProfile(nickname?: string, email?: string, avatar?: string) {
    await userApi.updateProfile({ nickname, email, avatar });
    await getUserInfo();
  }

  function logout() {
    userInfo.value = null;
    pendingUserInfoPromise = null;
  }

  return {
    userInfo,
    login,
    register,
    getUserInfo,
    ensureUserInfo,
    updatePassword,
    updateProfile,
    logout,
  };
});
