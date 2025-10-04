import { ApiResponse } from "../types/responae";

export class ApiService {
  private static baseURL: string =
    process.env.REACT_APP_API_URL || "http://localhost:8080";

  static async fetchApi<T>(endpoint: string): Promise<ApiResponse<T>> {
    try {
      const response = await fetch(`${this.baseURL}${endpoint}`);

      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      return (await response.json()) as ApiResponse<T>;
    } catch (error) {
      // Fallback response
      return {
        message: "API request failed",
        status: "error",
        result: null as T,
        timeStamp: new Date().toISOString(),
      };
    }
  }
}
