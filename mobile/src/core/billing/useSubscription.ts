import { useCallback, useEffect, useState } from "react";
import { useAuth } from "../auth/useAuth";
import {
  fetchOfferings,
  fetchRevenueCatStatus,
  purchaseSubscriptionPackage,
  restoreRevenueCatPurchases,
  SubscriptionPackage,
} from "./revenuecat";

interface PurchaseResult {
  success: boolean;
  isMock: boolean;
  message?: string;
}

export function useSubscription() {
  const { user, isAuthenticated, refreshUser } = useAuth();
  const [rcIsPro, setRcIsPro] = useState(false);
  const [offerings, setOfferings] = useState<SubscriptionPackage[]>([]);
  const [isMockMode, setIsMockMode] = useState(false);
  const [isLoading, setIsLoading] = useState(true);
  const [isPurchasing, setIsPurchasing] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const loadSubscriptionData = useCallback(async () => {
    setIsLoading(true);
    setError(null);
    try {
      const [status, offeringResult] = await Promise.all([
        fetchRevenueCatStatus(),
        fetchOfferings(),
      ]);
      setRcIsPro(status);
      setOfferings(offeringResult.packages);
      setIsMockMode(offeringResult.isMock);
    } catch (err) {
      setError(
        err instanceof Error
          ? err.message
          : "No se pudieron cargar los planes de suscripción."
      );
    } finally {
      setIsLoading(false);
    }
  }, []);

  useEffect(() => {
    if (isAuthenticated) {
      void loadSubscriptionData();
    } else {
      setRcIsPro(false);
      setIsLoading(false);
    }
  }, [isAuthenticated, loadSubscriptionData]);

  const purchasePackage = useCallback(
    async (pkg: SubscriptionPackage): Promise<PurchaseResult> => {
      setIsPurchasing(true);
      setError(null);
      try {
        const result = await purchaseSubscriptionPackage(pkg);
        if (result.isMock) {
          return {
            success: false,
            isMock: true,
            message:
              "Modo desarrollo (Expo Go): las compras reales requieren un Development Build nativo y API keys de RevenueCat.",
          };
        }

        setRcIsPro(result.isPro);
        await refreshUser().catch(() => {
          // Backend status will also sync via RevenueCat webhook.
        });

        return { success: result.isPro, isMock: false };
      } catch (err) {
        const message =
          err instanceof Error ? err.message : "No se pudo completar la compra.";
        setError(message);
        return { success: false, isMock: false, message };
      } finally {
        setIsPurchasing(false);
      }
    },
    [refreshUser]
  );

  const restorePurchases = useCallback(async (): Promise<PurchaseResult> => {
    setIsPurchasing(true);
    setError(null);
    try {
      const result = await restoreRevenueCatPurchases();
      if (result.isMock) {
        return {
          success: false,
          isMock: true,
          message:
            "Modo desarrollo (Expo Go): la restauración de compras requiere un Development Build nativo.",
        };
      }

      setRcIsPro(result.isPro);
      await refreshUser().catch(() => {
        // Ignore transient network errors on refresh.
      });

      return {
        success: result.isPro,
        isMock: false,
        message: result.isPro
          ? "Suscripción Pro restaurada correctamente."
          : "No se encontraron compras activas para restaurar.",
      };
    } catch (err) {
      const message =
        err instanceof Error
          ? err.message
          : "No se pudieron restaurar las compras.";
      setError(message);
      return { success: false, isMock: false, message };
    } finally {
      setIsPurchasing(false);
    }
  }, [refreshUser]);

  const isPro = Boolean(user?.is_pro) || rcIsPro;

  return {
    isPro,
    isMockMode,
    offerings,
    isLoading,
    isPurchasing,
    error,
    purchasePackage,
    restorePurchases,
    reload: loadSubscriptionData,
  };
}
