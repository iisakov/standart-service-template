// Типы для работы с API

export interface ApiResponse<T> {
  message: string;
  status: string;
  result: T;
  timeStamp: string;
}
