import { ConfigContext, ExpoConfig } from "expo/config";

export default ({ config }: ConfigContext): ExpoConfig => {
  const appName = process.env.EXPO_PUBLIC_APP_NAME ?? "Indie App Boilerplate";
  const bundleId = process.env.EXPO_PUBLIC_BUNDLE_ID ?? "com.indieapp.boilerplate";
  const apiUrl = process.env.EXPO_PUBLIC_API_URL ?? "http://localhost:8080";
  const revenueCatIosKey = process.env.EXPO_PUBLIC_REVENUECAT_IOS_KEY ?? "";
  const revenueCatAndroidKey = process.env.EXPO_PUBLIC_REVENUECAT_ANDROID_KEY ?? "";

  const slug = appName
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/(^-|-$)/g, "");

  return {
    ...config,
    name: appName,
    slug: slug || "indie-app-boilerplate",
    version: "1.0.0",
    orientation: "portrait",
    scheme: slug || "indieapp",
    userInterfaceStyle: "automatic",
    newArchEnabled: true,
    ios: {
      supportsTablet: true,
      bundleIdentifier: bundleId,
    },
    android: {
      package: bundleId,
      adaptiveIcon: {
        backgroundColor: "#0F172A",
      },
    },
    plugins: ["expo-router", "expo-secure-store", "expo-notifications"],
    experiments: {
      typedRoutes: true,
    },
    extra: {
      apiUrl,
      revenueCatIosKey,
      revenueCatAndroidKey,
    },
  };
};
