import Constants, { ExecutionEnvironment } from "expo-constants";
import { Platform } from "react-native";
import type {
  CustomerInfo,
  PurchasesOfferings,
  PurchasesPackage,
} from "react-native-purchases";

export interface SubscriptionPackage {
  identifier: string;
  title: string;
  description: string;
  priceString: string;
  periodLabel: string;
  rcPackage?: PurchasesPackage;
}

type PurchasesModule = typeof import("react-native-purchases").default;

let purchasesModule: PurchasesModule | null = null;
let isConfigured = false;
let warnedUnavailable = false;

const MOCK_PACKAGES: SubscriptionPackage[] = [
  {
    identifier: "pro_monthly",
    title: "Pro Mensual",
    description: "Acceso completo a todas las funciones Pro. Cancela cuando quieras.",
    priceString: "$4.99",
    periodLabel: "/ mes",
  },
  {
    identifier: "pro_yearly",
    title: "Pro Anual",
    description: "Ahorra un 40% con facturación anual y acceso ilimitado.",
    priceString: "$35.99",
    periodLabel: "/ año",
  },
];

export function isRunningInExpoGo(): boolean {
  return Constants.executionEnvironment === ExecutionEnvironment.StoreClient;
}

function getRevenueCatApiKey(): string {
  const extra = Constants.expoConfig?.extra as
    | { revenueCatIosKey?: string; revenueCatAndroidKey?: string }
    | undefined;

  if (Platform.OS === "ios") {
    return (
      process.env.EXPO_PUBLIC_REVENUECAT_IOS_KEY ?? extra?.revenueCatIosKey ?? ""
    );
  }
  if (Platform.OS === "android") {
    return (
      process.env.EXPO_PUBLIC_REVENUECAT_ANDROID_KEY ??
      extra?.revenueCatAndroidKey ??
      ""
    );
  }
  return "";
}

function loadPurchasesModule(): PurchasesModule | null {
  if (isRunningInExpoGo() || Platform.OS === "web") {
    if (!warnedUnavailable) {
      warnedUnavailable = true;
      console.warn(
        "[RevenueCat] Running in Expo Go or web: native purchases disabled, using safe mock fallback."
      );
    }
    return null;
  }

  if (purchasesModule) {
    return purchasesModule;
  }

  try {
    // Dynamic require prevents Expo Go from crashing on native module initialization.
    // eslint-disable-next-line @typescript-eslint/no-require-imports
    const mod = require("react-native-purchases") as {
      default?: PurchasesModule;
    };
    purchasesModule = mod.default ?? null;
    return purchasesModule;
  } catch (err) {
    if (!warnedUnavailable) {
      warnedUnavailable = true;
      console.warn(
        "[RevenueCat] Native module unavailable, falling back to mock mode:",
        err
      );
    }
    return null;
  }
}

export function isRevenueCatAvailable(): boolean {
  const apiKey = getRevenueCatApiKey();
  return apiKey.trim().length > 0 && loadPurchasesModule() !== null;
}

export function configureRevenueCat(appUserID?: string): boolean {
  const Purchases = loadPurchasesModule();
  const apiKey = getRevenueCatApiKey();

  if (!Purchases || !apiKey) {
    if (!warnedUnavailable) {
      warnedUnavailable = true;
      console.warn(
        "[RevenueCat] Missing API key or native module; operating in mock mode."
      );
    }
    return false;
  }

  if (!isConfigured) {
    Purchases.configure({
      apiKey,
      appUserID,
    });
    isConfigured = true;
  }

  return true;
}

export async function loginRevenueCat(userId: string): Promise<void> {
  if (!configureRevenueCat(userId)) {
    return;
  }

  const Purchases = loadPurchasesModule();
  if (!Purchases) return;

  try {
    await Purchases.logIn(userId);
  } catch (err) {
    console.warn("[RevenueCat] logIn failed:", err);
  }
}

export async function logoutRevenueCat(): Promise<void> {
  if (!isConfigured) return;

  const Purchases = loadPurchasesModule();
  if (!Purchases) return;

  try {
    await Purchases.logOut();
  } catch (err) {
    console.warn("[RevenueCat] logOut failed:", err);
  }
}

function hasActiveEntitlement(info: CustomerInfo): boolean {
  return Object.keys(info.entitlements.active).length > 0;
}

export async function fetchRevenueCatStatus(): Promise<boolean> {
  if (!configureRevenueCat()) {
    return false;
  }

  const Purchases = loadPurchasesModule();
  if (!Purchases) return false;

  try {
    const info = await Purchases.getCustomerInfo();
    return hasActiveEntitlement(info);
  } catch (err) {
    console.warn("[RevenueCat] getCustomerInfo failed:", err);
    return false;
  }
}

function mapOfferings(offerings: PurchasesOfferings): SubscriptionPackage[] {
  const current = offerings.current;
  if (!current || current.availablePackages.length === 0) {
    return [];
  }

  return current.availablePackages.map((pkg) => ({
    identifier: pkg.identifier,
    title: pkg.product.title,
    description: pkg.product.description,
    priceString: pkg.product.priceString,
    periodLabel: pkg.packageType === "ANNUAL" ? "/ año" : "/ mes",
    rcPackage: pkg,
  }));
}

export async function fetchOfferings(): Promise<{
  packages: SubscriptionPackage[];
  isMock: boolean;
}> {
  if (!configureRevenueCat()) {
    return { packages: MOCK_PACKAGES, isMock: true };
  }

  const Purchases = loadPurchasesModule();
  if (!Purchases) {
    return { packages: MOCK_PACKAGES, isMock: true };
  }

  const offerings = await Purchases.getOfferings();
  return { packages: mapOfferings(offerings), isMock: false };
}

export async function purchaseSubscriptionPackage(
  pkg: SubscriptionPackage
): Promise<{ isPro: boolean; isMock: boolean }> {
  if (!pkg.rcPackage || !configureRevenueCat()) {
    console.warn(
      "[RevenueCat] Purchase triggered in mock mode for package:",
      pkg.identifier
    );
    return { isPro: false, isMock: true };
  }

  const Purchases = loadPurchasesModule();
  if (!Purchases) {
    return { isPro: false, isMock: true };
  }

  const { customerInfo } = await Purchases.purchasePackage(pkg.rcPackage);
  return { isPro: hasActiveEntitlement(customerInfo), isMock: false };
}

export async function restoreRevenueCatPurchases(): Promise<{
  isPro: boolean;
  isMock: boolean;
}> {
  if (!configureRevenueCat()) {
    console.warn("[RevenueCat] Restore purchases triggered in mock mode.");
    return { isPro: false, isMock: true };
  }

  const Purchases = loadPurchasesModule();
  if (!Purchases) {
    return { isPro: false, isMock: true };
  }

  const customerInfo = await Purchases.restorePurchases();
  return { isPro: hasActiveEntitlement(customerInfo), isMock: false };
}
