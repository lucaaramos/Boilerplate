import { useRouter } from "expo-router";
import React, { useState } from "react";
import { Text, View } from "react-native";
import { useAuth } from "@/core/auth/useAuth";
import { useSubscription } from "@/core/billing/useSubscription";
import { Button, Card, ScreenContainer } from "@/core/ui";

export default function SettingsScreen() {
  const router = useRouter();
  const { user, logout, refreshUser } = useAuth();
  const { isPro } = useSubscription();
  const [loggingOut, setLoggingOut] = useState(false);
  const [refreshing, setRefreshing] = useState(false);

  const handleLogout = async () => {
    setLoggingOut(true);
    try {
      await logout();
    } finally {
      setLoggingOut(false);
    }
  };

  const handleRefreshProfile = async () => {
    setRefreshing(true);
    try {
      await refreshUser();
    } finally {
      setRefreshing(false);
    }
  };

  return (
    <ScreenContainer scrollable className="gap-5">
      <Text className="text-2xl font-bold text-slate-900">Ajustes</Text>

      <Card className="gap-3">
        <Text className="text-xs font-semibold uppercase tracking-wider text-slate-500">
          Cuenta
        </Text>
        <View>
          <Text className="text-sm text-slate-500">Correo electrónico</Text>
          <Text className="mt-0.5 text-base font-medium text-slate-900">
            {user?.email ?? "—"}
          </Text>
        </View>

        <View className="flex-row items-center justify-between border-t border-slate-100 pt-3">
          <View>
            <Text className="text-sm text-slate-500">Suscripción</Text>
            <Text className="mt-0.5 text-base font-semibold text-slate-900">
              {isPro ? "Plan Pro activo" : "Plan Gratuito"}
            </Text>
            {user?.pro_expires_at ? (
              <Text className="mt-0.5 text-xs text-slate-500">
                Vence: {new Date(user.pro_expires_at).toLocaleDateString()}
              </Text>
            ) : null}
          </View>

          <View
            className={`rounded-full px-3 py-1 ${
              isPro ? "bg-indigo-100" : "bg-slate-200"
            }`}
          >
            <Text
              className={`text-xs font-bold uppercase ${
                isPro ? "text-indigo-700" : "text-slate-700"
              }`}
            >
              {isPro ? "PRO" : "FREE"}
            </Text>
          </View>
        </View>

        <Button
          title={isPro ? "Gestionar suscripción" : "Pasar a Pro"}
          onPress={() => router.push("/paywall")}
          className="mt-2"
        />

        <Button
          title="Sincronizar estado de cuenta"
          variant="secondary"
          loading={refreshing}
          onPress={handleRefreshProfile}
        />
      </Card>

      <View className="mt-auto pt-4">
        <Button
          title="Cerrar sesión"
          variant="danger"
          loading={loggingOut}
          onPress={handleLogout}
        />
      </View>
    </ScreenContainer>
  );
}
