import Constants from "expo-constants";
import * as Device from "expo-device";
import * as Notifications from "expo-notifications";
import { useEffect, useState } from "react";
import { Platform } from "react-native";
import { saveStoredPushToken } from "../api/client";
import { DevicePlatform } from "../api/types";
import { registerDeviceTokenRequest } from "../auth/service";

Notifications.setNotificationHandler({
  handleNotification: async () => ({
    shouldShowAlert: true,
    shouldPlaySound: true,
    shouldSetBadge: false,
  }),
});

async function getExpoPushToken(): Promise<string | null> {
  if (!Device.isDevice) {
    console.warn(
      "[Push] Push notifications require a physical device; skipping token registration."
    );
    return null;
  }

  if (Platform.OS === "android") {
    await Notifications.setNotificationChannelAsync("default", {
      name: "default",
      importance: Notifications.AndroidImportance.MAX,
      vibrationPattern: [0, 250, 250, 250],
    });
  }

  const { status: existingStatus } = await Notifications.getPermissionsAsync();
  let finalStatus = existingStatus;

  if (existingStatus !== "granted") {
    const { status } = await Notifications.requestPermissionsAsync();
    finalStatus = status;
  }

  if (finalStatus !== "granted") {
    console.warn("[Push] Notification permission not granted.");
    return null;
  }

  const extra = Constants.expoConfig?.extra as
    | { eas?: { projectId?: string } }
    | undefined;
  const projectId = extra?.eas?.projectId ?? Constants.easConfig?.projectId;

  const tokenResponse = await Notifications.getExpoPushTokenAsync(
    projectId ? { projectId } : undefined
  );

  return tokenResponse.data;
}

/**
 * Requests notification permissions on physical devices and syncs the Expo push token
 * with POST /api/v1/users/device-token whenever the user is authenticated.
 */
export function usePushNotifications(enabled: boolean) {
  const [expoPushToken, setExpoPushToken] = useState<string | null>(null);

  useEffect(() => {
    if (!enabled) {
      setExpoPushToken(null);
      return;
    }

    if (Platform.OS !== "ios" && Platform.OS !== "android") {
      return;
    }

    const platform: DevicePlatform = Platform.OS;
    let cancelled = false;

    const register = async () => {
      try {
        const token = await getExpoPushToken();
        if (!token || cancelled) return;

        await registerDeviceTokenRequest({
          expo_push_token: token,
          platform,
        });
        await saveStoredPushToken(token);

        if (!cancelled) {
          setExpoPushToken(token);
        }
      } catch (err) {
        console.warn("[Push] Failed to register device token:", err);
      }
    };

    void register();

    return () => {
      cancelled = true;
    };
  }, [enabled]);

  return { expoPushToken };
}
