import { create } from 'zustand';
import { authApi } from '../api/endpoints';

export const useAuthStore = create((set, get) => ({
  user: null,
  license: null,
  publicSetting: { app_name: 'YUME CBT', app_logo: null },
  initialized: false,

  setSession: (token, user) => {
    if (token) {
      localStorage.setItem('cbt_token', token);
    }
    set({ user, initialized: true });
  },

  clearSession: () => {
    localStorage.removeItem('cbt_token');
    set({ user: null });
  },

  fetchPublicSettings: async () => {
    try {
      const publicSetting = await authApi.getPublicSettings();
      if (publicSetting) {
        set({ publicSetting });
      }
    } catch {
      // Keep defaults
    }
  },

  bootstrap: async () => {
    await get().fetchPublicSettings();
    const token = localStorage.getItem('cbt_token');
    if (!token) {
      set({ user: null, initialized: true });
      return;
    }

    try {
      const data = await authApi.me();
      set({
        user: data.user,
        license: data.license,
        initialized: true,
      });
    } catch {
      localStorage.removeItem('cbt_token');
      set({ user: null, initialized: true });
    }
  },

  logout: async () => {
    const current = get().user;
    try {
      if (current?.role === 'student') {
        await authApi.logoutStudent();
      } else {
        await authApi.logoutStaff();
      }
    } catch {
      // Ignore network errors on logout
    } finally {
      localStorage.removeItem('cbt_token');
      set({ user: null });
    }
  },
}));
