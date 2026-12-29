import { useRouter } from "expo-router";
import React, { useEffect, useState } from "react";
import { ActivityIndicator, Pressable, Text, View } from "react-native";
import { SubscriptionPackage } from "@/core/billing/revenuecat";
import { useSubscription } from "@/core/billing/useSubscription";
import { Button, Card, ScreenContainer } from "@/core/ui";

export default function PaywallModal() {
  const router = useRouter();
  const {
    isPro,
    isMockMode,
    offerings,
    isLoading,
    isPurchasing,
    error,
    purchasePackage,
    restorePurchases,
  } = useSubscription();

  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [feedback, setFeedback] = useState<string | null>(null);

  useEffect(() => {
    if (!selectedId && offerings.length > 0) {
      setSelectedId(offerings[0]?.identifier ?? null);
    }
  }, [offerings, selectedId]);

  const selectedPackage: SubscriptionPackage | undefined = offerings.find(
    (pkg) => pkg.identifier === selectedId
  );

  const handlePurchase = async () => {
    if (!selectedPackage) return;
    setFeedback(null);

    const result = await purchasePackage(selectedPackage);
    if (result.success) {
      router.back();
      return;
    }
    if (result.message) {
      setFeedback(result.message);
    }
  };

  const handleRestore = async () => {
    setFeedback(null);
    const result = await restorePurchases();
    if (result.message) {
      setFeedback(result.message);
    }
    if (result.success) {
      router.back();
    }
  };

  return (
    <ScreenContainer scrollable className="gap-5">
      <View className="flex-row items-center justify-between">
        <Text className="text-2xl font-bold text-slate-900">
          Hazte Pro
        </Text>
        <Button
          title="Cerrar"
          variant="ghost"
          onPress={() => router.back()}
          className="h-9 px-2"
        />
      </View>

      <Text className="text-base text-slate-600">
        Desbloquea acceso ilimitado a todas las funciones premium y sincroniza
        tu suscripción en todos tus dispositivos.
      </Text>

      {isMockMode ? (
        <View className="rounded-xl border border-amber-200 bg-amber-50 p-3">
          <Text className="text-xs leading-4 text-amber-800">
            Modo desarrollo: RevenueCat está en modo simulado (Expo Go o sin API
            keys configuradas). Los planes mostrados son de ejemplo.
          </Text>
        </View>
      ) : null}

      {isPro ? (
        <Card className="border-emerald-200 bg-emerald-50">
          <Text className="text-base font-semibold text-emerald-900">
            Ya tienes una suscripción Pro activa
          </Text>
          <Text className="mt-1 text-sm text-emerald-800">
            Disfruta de todos los beneficios incluidos en tu plan.
          </Text>
        </Card>
      ) : null}

      {error || feedback ? (
        <View className="rounded-xl border border-slate-200 bg-slate-100 p-3">
          <Text className="text-sm text-slate-700">{error ?? feedback}</Text>
        </View>
      ) : null}

      {isLoading ? (
        <View className="items-center py-10">
          <ActivityIndicator size="large" color="#4F46E5" />
        </View>
      ) : offerings.length === 0 ? (
        <Card>
          <Text className="text-sm text-slate-600">
            No hay planes disponibles en este momento.
          </Text>
        </Card>
      ) : (
        <View className="gap-3">
          {offerings.map((pkg) => {
            const isSelected = pkg.identifier === selectedId;
            return (
              <Pressable
                key={pkg.identifier}
                onPress={() => setSelectedId(pkg.identifier)}
              >
                <Card
                  className={
                    isSelected
                      ? "border-2 border-indigo-600 bg-indigo-50/40"
                      : "border border-slate-200 bg-white"
                  }
                >
                  <View className="flex-row items-center justify-between">
                    <Text className="text-base font-semibold text-slate-900">
                      {pkg.title}
                    </Text>
                    <Text className="text-lg font-bold text-indigo-600">
                      {pkg.priceString}{" "}
                      <Text className="text-xs font-normal text-slate-500">
                        {pkg.periodLabel}
                      </Text>
                    </Text>
                  </View>
                  <Text className="mt-1 text-sm text-slate-600">
                    {pkg.description}
                  </Text>
                </Card>
              </Pressable>
            );
          })}
        </View>
      )}

      <View className="mt-2 gap-3">
        <Button
          title="Suscribirme"
          onPress={handlePurchase}
          loading={isPurchasing}
          disabled={!selectedPackage || isLoading || isPro}
        />
        <Button
          title="Restaurar compras"
          variant="ghost"
          onPress={handleRestore}
          disabled={isPurchasing}
        />
      </View>
    </ScreenContainer>
  );
}
