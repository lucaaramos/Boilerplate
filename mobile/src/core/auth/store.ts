import { create } from "zustand";
import {
  clearStoredPushToken,
  clearTokens,
  getAccessToken,
  getRefreshToken,
  getStoredPushToken,
  saveTokens,
  setUnauthorizedHandler,
} from "../api/client";
import { User } from "../api/types";
import { loginRevenueCat, logoutRevenueCat } from "../billing/revenuecat";
import {
  deleteDeviceTokenRequest,
  getMeRequest,
  loginRequest,
  registerRequest,
} from "./service";

interface AuthState {
  user: User | null;
  isAuthenticated: boolean;
  isLoading: boolean;
  hydrate: () => Promise<void>;
  login: (email: string, password: string) => Promise<void>;
  register: (email: string, password: string) => Promise<void>;
  refreshUser: () => Promise<void>;
  logout: () => Promise<void>;
}

export const useAuthStore = create<AuthState>((set) => ({
  user: null,
  isAuthenticated: false,
  isLoading: true,

  hydrate: async () => {
    set({ isLoading: true });
    try {
      const [accessToken, refreshToken] = await Promise.all([
        getAccessToken(),
        getRefreshToken(),
      ]);

      if (!accessToken && !refreshToken) {
        set({ user: null, isAuthenticated: false, isLoading: false });
        return;
      }

      const user = await getMeRequest();
      await loginRevenueCat(user.id);
      set({ user, isAuthenticated: true, isLoading: false });
    } catch {
      await clearTokens();
      set({ user: null, isAuthenticated: false, isLoading: false });
    }
  },

  login: async (email: string, password: string) => {
    const res = await loginRequest({ email: email.trim(), password });
    await saveTokens(res.access_token, res.refresh_token);
    await loginRevenueCat(res.user.id);
    set({ user: res.user, isAuthenticated: true, isLoading: false });
  },

  register: async (email: string, password: string) => {
    const res = await registerRequest({ email: email.trim(), password });
    await saveTokens(res.access_token, res.refresh_token);
    await loginRevenueCat(res.user.id);
    set({ user: res.user, isAuthenticated: true, isLoading: false });
  },

  refreshUser: async () => {
    const user = await getMeRequest();
    set({ user, isAuthenticated: true });
  },

  logout: async () => {
    try {
      const pushToken = await getStoredPushToken();
      if (pushToken) {
        await deleteDeviceTokenRequest({ expo_push_token: pushToken }).catch(() => {
          // Ignore network failures during logout so local session is always cleared.
        });
        await clearStoredPushToken();
      }
    } finally {
      await logoutRevenueCat();
      await clearTokens();
      set({ user: null, isAuthenticated: false, isLoading: false });
    }
  },
}));

setUnauthorizedHandler(() => {
  void logoutRevenueCat();
  useAuthStore.setState({
    user: null,
    isAuthenticated: false,
    isLoading: false,
  });
});
