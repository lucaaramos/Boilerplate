import { apiClient } from "../api/client";
import {
  AuthResponse,
  DeleteDeviceTokenRequest,
  DeviceTokenRequest,
  DeviceTokenResponse,
  LoginRequest,
  RegisterRequest,
  User,
} from "../api/types";

export async function loginRequest(payload: LoginRequest): Promise<AuthResponse> {
  const { data } = await apiClient.post<AuthResponse>("/api/v1/auth/login", payload);
  return data;
}

export async function registerRequest(
  payload: RegisterRequest
): Promise<AuthResponse> {
  const { data } = await apiClient.post<AuthResponse>(
    "/api/v1/auth/register",
    payload
  );
  return data;
}

export async function getMeRequest(): Promise<User> {
  const { data } = await apiClient.get<User>("/api/v1/users/me");
  return data;
}

export async function registerDeviceTokenRequest(
  payload: DeviceTokenRequest
): Promise<DeviceTokenResponse> {
  const { data } = await apiClient.post<DeviceTokenResponse>(
    "/api/v1/users/device-token",
    payload
  );
  return data;
}

export async function deleteDeviceTokenRequest(
  payload: DeleteDeviceTokenRequest
): Promise<void> {
  await apiClient.delete("/api/v1/users/device-token", { data: payload });
}
