import axios from "axios";

export interface ApiErrorBody {
  code: string;
  message: string;
}

export interface ApiErrorEnvelope {
  error: ApiErrorBody;
}

export interface User {
  id: string;
  email: string;
  is_pro: boolean;
  pro_expires_at: string | null;
}

export interface TokenPair {
  access_token: string;
  refresh_token: string;
  token_type: string;
  expires_in: number;
}

export interface AuthResponse extends TokenPair {
  user: User;
}

export interface LoginRequest {
  email: string;
  password: string;
}

export interface RegisterRequest {
  email: string;
  password: string;
}

export interface RefreshRequest {
  refresh_token: string;
}

export type DevicePlatform = "ios" | "android";

export interface DeviceTokenRequest {
  expo_push_token: string;
  platform: DevicePlatform;
}

export interface DeviceTokenResponse {
  id: string;
  expo_push_token: string;
  platform: DevicePlatform;
  updated_at: string;
}

export interface DeleteDeviceTokenRequest {
  expo_push_token: string;
}

/**
 * Extracts a user-friendly error message from a backend ApiErrorEnvelope or generic error.
 */
export function extractApiErrorMessage(
  err: unknown,
  fallback = "Ocurrió un error inesperado. Intenta nuevamente."
): string {
  if (axios.isAxiosError<ApiErrorEnvelope>(err)) {
    const backendMessage = err.response?.data?.error?.message;
    if (typeof backendMessage === "string" && backendMessage.trim().length > 0) {
      return backendMessage;
    }
    if (!err.response) {
      return "No se pudo conectar con el servidor. Verifica tu conexión.";
    }
  }
  if (err instanceof Error && err.message.trim().length > 0) {
    return err.message;
  }
  return fallback;
}
