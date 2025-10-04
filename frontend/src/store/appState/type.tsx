export interface AppState {
  apiStatus: boolean;
  apiStatusLoading: boolean;

  loading: boolean;
  error: string | null;

  checkApiStatus: () => Promise<void>;
}
