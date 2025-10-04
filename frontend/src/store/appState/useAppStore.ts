import { create } from "zustand";
import { AppState } from "./type";
import { ApiService } from "../../services/api";

export const useAppStore = create<AppState>((set) => ({
  apiStatus: false,
  apiStatusLoading: false,
  loading: false,
  error: null,

  checkApiStatus: async () => {
    set({ apiStatusLoading: true, error: null });
    try {
      const response = await ApiService.fetchApi<{ result: boolean }>(
        "/health",
      );
      set({
        apiStatus: response.result ? true : false,
        apiStatusLoading: false,
      });
    } catch (error) {
      set({
        apiStatus: false,
        apiStatusLoading: false,
        error: "Failed to check API status",
      });
    }
  },
}));
