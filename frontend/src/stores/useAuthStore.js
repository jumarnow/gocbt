import { create } from 'zustand';
import { authApi } from '../api/endpoints';

export const useAuthStore = create((set, get) => ({
  user: null,
  license: null,
  publicSetting: { app_name: 'YUME CBT', app_logo: null },
  initialized: false,

  setSession: (token, user, extra = {}) => {
    if (token) {
      localStorage.setItem('cbt_token', token);
    }
    set((state) => ({
      user,
      license: extra.license !== undefined ? extra.license : state.license,
      publicSetting: extra.school_setting || state.publicSetting,
      initialized: true,
    }));
  },

  clearSession: () => {
    localStorage.removeItem('cbt_token');
    set({ user: null, license: null });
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
      set({ user: null, license: null, initialized: true });
      return;
    }

    try {
      const data = await authApi.me();
      set((state) => ({
        user: data.user,
        license: data.license,
        publicSetting: data.school_setting || state.publicSetting,
        initialized: true,
      }));
    } catch {
      localStorage.removeItem('cbt_token');
      set({ user: null, license: null, initialized: true });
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
      set({ user: null, license: null });
      await get().fetchPublicSettings();
    }
  },
}));
