import { defineStore } from 'pinia';
import * as userApi from '@/api/user';
import { ref } from 'vue';
import type { UserInfo } from '@/types/user';

export const useUserStore = defineStore('user', () => {
  const userInfo = ref<UserInfo | null>(null);

  async function login(username: string, password: string) {
    await userApi.login({ username, password });
    await getUserInfo();
  }

  async function register(username: string, password: string, nickname?: string, email?: string) {
    await userApi.register({ username, password, nickname, email });
  }

  async function getUserInfo() {
    const res = await userApi.getUserInfo();
    userInfo.value = res.data;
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
  }

  return {
    userInfo,
    login,
    register,
    getUserInfo,
    updatePassword,
    updateProfile,
    logout,
  };
});


interface UserState {
  userInfo: any | null;
}
